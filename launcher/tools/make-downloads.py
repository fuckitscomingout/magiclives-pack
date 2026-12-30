#!/usr/bin/env python3
"""Make the three downloads for players. Each one is a single file with the launcher and everything it installs.

  make-downloads.py --mod magiclives-1.0.0.jar --version 1.0.0 [--sources]

It writes into launcher/dist/downloads (or --out):
  FleshCraft-Windows.exe     the launcher with its files behind it in the same file
  FleshCraft-Mac.zip         the app with its files inside, for Apple chips and Intel
  FleshCraft-Linux.tar.gz    a folder with the launcher, made like the one for Windows
  CONTENTS.txt, SHA256SUMS   what is in them, and the checksums
  FleshCraft-Sources.zip     with --sources: the source code that the licenses of Java, Prism and some mods ask for.
                             It belongs next to the downloads in the release.
and the version, addresses, sizes and checksums into website/config.js (--website, or --no-website to leave it alone).

  --tag       the GitHub release that will hold the files. Default: fleshcraft-VERSION
  --cache     where the official files of Prism, Java and the mods are kept between runs. Missing ones are downloaded, and
              every file has to match its known checksum. Default: ~/.cache/fleshcraft-downloads
  --no-build  use the launcher that is in dist/ already

This tool does not publish anything.
"""
import argparse, gzip, hashlib, io, json, re, shutil, subprocess, sys, tarfile, tomllib, urllib.request, zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
LAUNCHER, PACK = HERE.parent, HERE.parents[1]
DATE = (2026, 1, 1, 0, 0, 0)
PRISM = "https://github.com/PrismLauncher/PrismLauncher/releases/download/12.0.0/"
JAVA = "https://github.com/adoptium/temurin17-binaries/releases/download/jdk-17.0.21.1%2B2/"
ARCHIVES = {
    "OpenJDK17U-jre_aarch64_mac_hotspot_17.0.21.1_2.tar.gz": (JAVA, "398046289ca1acef2d3800d74c55a31f08b2fee32a17ee7c1c4e4ad7489f8311"),
    "OpenJDK17U-jre_x64_linux_hotspot_17.0.21.1_2.tar.gz": (JAVA, "5a092a0bc21de4c3d855480edd7945be9cfe157b38cdb84dac280511893bb009"),
    "OpenJDK17U-jre_x64_mac_hotspot_17.0.21.1_2.tar.gz": (JAVA, "5b92ba9954ca63470e896cb50acd17c94dc95d03208803617d04dc53ea2c845b"),
    "OpenJDK17U-jre_x64_windows_hotspot_17.0.21.1_2.zip": (JAVA, "739d8f2fd286dc2736d55cc8c9260980baefd275ad48cda242335bb0f08e0795"),
    "PrismLauncher-Linux-Qt6-Portable-12.0.0.tar.gz": (PRISM, "2a3e849fa41c1b19721c13d8b9a4058eb883ba75bcd8986982811fbb5b4390bb"),
    "PrismLauncher-Windows-MinGW-w64-Portable-12.0.0.zip": (PRISM, "5bbcca31731ec5e267e8492899f51f983b4ee2ba79e220d1ba467c651073e593"),
    "PrismLauncher-macOS-12.0.0.zip": (PRISM, "b39642404030a6200d3b064a5975a47c3dc32bc863e13554c46149a79d6b808b"),
}
# exactly the versions that licenses/READ-ME.txt names
SOURCES = {"PrismLauncher-12.0.0.tar.gz": PRISM + "PrismLauncher-12.0.0.tar.gz",
           "OpenJDK17U-jdk-sources_17.0.21.1_2.tar.gz": JAVA + "OpenJDK17U-jdk-sources_17.0.21.1_2.tar.gz",
           "what-is-going-on-1.0.2.tar.gz": "https://github.com/eyecrasher0/what-is-going-on/archive/refs/tags/wigo-1.0.2.tar.gz",
           "Oculus-1.8.0.tar.gz": "https://github.com/Asek3/Oculus/archive/5751a2f6b8.tar.gz",
           "glsl-transformer-2.0.0-pre13.tar.gz": "https://github.com/IrisShaders/glsl-transformer/archive/refs/tags/v2.0.0-pre13.tar.gz",
           "embeddium-0.3.31.tar.gz": "https://github.com/embeddedt/embeddium/archive/87d1a75aec.tar.gz",
           "Curios-5.14.1.tar.gz": "https://github.com/TheIllusiveC4/Curios/archive/a91da6ba23.tar.gz"}
# the shader's license forbids handing it out, Minecraft belongs to Mojang, and the pack no longer has the other two
NEVER = re.compile(r"complementary|shaderpacks/|(^|/)minecraft/|xaero|fog", re.I)


def digest(path, kind="sha256"):
    with open(path, "rb") as f:
        return hashlib.file_digest(f, kind).hexdigest()


def fetch(url, to, kind=None, want=None):
    if not to.is_file() or want and digest(to, kind) != want:
        print(f"  getting {to.name}")
        to.parent.mkdir(parents=True, exist_ok=True)
        part = to.with_name(to.name + ".part")
        with urllib.request.urlopen(urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"}), timeout=120) as r, open(part, "wb") as f:
            shutil.copyfileobj(r, f, 1 << 20)
        part.replace(to)
        if want and digest(to, kind) != want:
            to.unlink()
            sys.exit(f"{url}\nis not the file it should be")
    return to


def entry(name, packed):
    z = zipfile.ZipInfo(name, date_time=DATE)
    z.create_system, z.external_attr = 3, 0o100644 << 16
    z.compress_type = zipfile.ZIP_STORED if packed else zipfile.ZIP_DEFLATED
    return z


def add_kit(program, kit, out):
    """Write the program and behind it the kit as a zip. The zip's comment says where the program ends (own.go)."""
    shutil.copyfile(program, out)
    length = out.stat().st_size
    with open(out, "r+b") as f, zipfile.ZipFile(f, "a") as z:
        for p in sorted(kit.rglob("*")):
            if p.is_file():
                z.writestr(entry(p.relative_to(kit).as_posix(), p.suffix in (".jar", ".zip", ".gz")), p.read_bytes())
        z.comment = f"FleshCraft kit after {length}".encode()


def check(kit):
    for f in json.loads((kit / "fleshcraft-files.json").read_text("utf-8"))["files"]:
        if NEVER.search(f["path"]):
            sys.exit(f"{f['path']} must not be in a download")
        if f["path"].endswith(".jar"):
            with zipfile.ZipFile(kit / f["path"]) as z:
                about = z.read("META-INF/mods.toml").decode("utf-8")
            if m := re.search(r'modId\s*=\s*"(xaero\w*|\w*fog\w*)"', about):
                sys.exit(f"{f['path']} is {m[1]}, which must not be in a download")


def main():
    a = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    a.add_argument("--mod", type=Path, required=True); a.add_argument("--version", required=True); a.add_argument("--tag")
    a.add_argument("--out", type=Path, default=LAUNCHER / "dist/downloads"); a.add_argument("--cache", type=Path)
    a.add_argument("--website", type=Path, default=PACK / "website"); a.add_argument("--no-website", action="store_true")
    a.add_argument("--sources", action="store_true"); a.add_argument("--no-build", action="store_true")
    o = a.parse_args()
    tag, dist = o.tag or f"fleshcraft-{o.version}", LAUNCHER / "dist"
    if not re.fullmatch(r"\d+(\.\d+)+", o.version):
        sys.exit("--version has to be numbers with dots, like 1.0.0")
    cache = o.cache or Path.home() / ".cache/fleshcraft-downloads"
    print("Official files")
    for name, (url, want) in ARCHIVES.items():
        fetch(url + name, cache / "archives" / name, "sha256", want)
    pack = tomllib.loads((PACK / "pack.toml").read_text("utf-8"))
    for f in sorted((PACK / "mods").glob("*.pw.toml")):
        if f.name == "magiclives.pw.toml":
            continue  # --mod
        meta = tomllib.loads(f.read_text("utf-8"))
        get = meta["download"]
        url = get.get("url") or "https://www.curseforge.com/api/v1/mods/{project-id}/files/{file-id}/download".format(**meta["update"]["curseforge"])
        fetch(url, cache / "game/mods" / meta["filename"], get["hash-format"], get["hash"])

    if not o.no_build:
        print("Launcher")
        subprocess.run([LAUNCHER / "build.sh"], check=True, stdout=subprocess.DEVNULL)
    shutil.rmtree(o.out, ignore_errors=True)
    work = o.out / "work"
    work.mkdir(parents=True)
    kits = {}
    for system in ("windows", "mac", "linux"):
        kits[system] = work / system / "FleshCraft-Files"
        subprocess.run([sys.executable, HERE / "make-kit.py", "--game", cache / "game", "--archives", cache / "archives", "--out", kits[system],
                        "--system", system, "--mod", o.mod, "--version", o.version], check=True)
        check(kits[system])

    windows, mac, linux = (o.out / n for n in ("FleshCraft-Windows.exe", "FleshCraft-Mac.zip", "FleshCraft-Linux.tar.gz"))
    add_kit(dist / "FleshCraft-Launcher.exe", kits["windows"], windows)

    app = work / "FleshCraft Launcher.app"
    shutil.copytree(dist / app.name, app, symlinks=True)
    shutil.rmtree(app / "Contents/_CodeSignature", ignore_errors=True)
    shutil.copytree(kits["mac"], app / "Contents/Resources/FleshCraft-Files")
    subprocess.run(["rcodesign", "sign", app], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    subprocess.run([sys.executable, HERE / "zipapp.py", mac.resolve(), app.name], check=True, cwd=work)

    both = work / "FleshCraft"
    add_kit(dist / "FleshCraft-Launcher-Linux", kits["linux"], both)
    with open(linux, "wb") as f, gzip.GzipFile("", "wb", 1, f, mtime=0) as g, tarfile.open(fileobj=g, mode="w") as t:
        def put(name, body, mode):
            i = tarfile.TarInfo("FleshCraft/" + name)
            i.size, i.mode, i.mtime = len(body), mode, 1767225600
            t.addfile(i, io.BytesIO(body))
        put("FleshCraft", both.read_bytes(), 0o755)
        for p in sorted((LAUNCHER / "licenses").iterdir()):
            put("licenses/" + p.name, p.read_bytes(), 0o644)

    said, config = [f"FleshCraft {o.version}: what is in the downloads\n"], {}
    for system, file in (("windows", windows), ("mac", mac), ("linux", linux)):
        size, sha = file.stat().st_size, digest(file)
        config[system] = {"file": file.name, "url": f"https://github.com/fuckitscomingout/magiclives-pack/releases/download/{tag}/{file.name}", "bytes": size, "sha256": sha}
        said.append(f"{file.name}  {size:,} bytes\n  sha256 {sha}\n  the launcher, and:")
        said += [f"    {f['sha256']}  {f['size']:>12,}  {f['path']}" for f in json.loads((kits[system] / "fleshcraft-files.json").read_text("utf-8"))["files"]] + [""]
    shutil.rmtree(work)
    if o.sources:
        print("Source code")
        got = [fetch(url, cache / "sources" / name) for name, url in SOURCES.items()]
        with zipfile.ZipFile(o.out / "FleshCraft-Sources.zip", "w") as z:
            z.writestr(entry("READ-ME.txt", False), (LAUNCHER / "licenses/READ-ME.txt").read_bytes())
            for p in got:
                z.writestr(entry(p.name, True), p.read_bytes())
    (o.out / "CONTENTS.txt").write_text("\n".join(said), "utf-8")
    sums = "".join(f"{digest(p)}  {p.name}\n" for p in sorted(o.out.iterdir()) if p.name.startswith("FleshCraft-"))
    (o.out / "SHA256SUMS").write_text(sums, "utf-8")
    if not o.no_website:
        body = json.dumps({"version": o.version, "minecraft": pack["versions"]["minecraft"], "downloads": config}, indent=2)
        (o.website / "config.js").write_text("// The only place with the version, the addresses, the sizes and the checksums of the downloads.\n"
                                             f"// launcher/tools/make-downloads.py writes this file.\nexport const config = {body};\n", "utf-8")
        shutil.copyfile(LAUNCHER / "licenses/READ-ME.txt", o.website / "licenses.txt")
    print(sums, end="")


main()
