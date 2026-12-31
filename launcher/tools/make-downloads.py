#!/usr/bin/env python3
"""Make the three downloads for players. Each one is a single file with the launcher and everything it installs.

  make-downloads.py --mod magiclives-1.0.3.jar --window fleshcraft-window-1.0.3.jar [--version 1.0.3] [--sources]

The version is the one the mod jar gives itself, unless --version says otherwise (then both have to agree). --window is the
game's first window, which is made together with the mod from 1.0.3 on (see make-kit.py).

It writes into launcher/dist/downloads (or --out):
  FleshCraft-Windows.exe     the launcher with its files behind it in the same file
  FleshCraft-Mac.zip         the app with its files inside, for Apple chips and Intel
  FleshCraft-Linux.tar.gz    a folder with the launcher, made like the one for Windows
  magiclives-….jar           the mod jar itself, for the server
  channel/                   the update channel: channel.json and the files it names (see update.go)
  PUBLISH.sh, NOTES.md       the commands that publish all of it as a GitHub release, and its text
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
                if "META-INF/mods.toml" not in z.namelist():
                    continue  # the game's first window is no mod
                about = z.read("META-INF/mods.toml").decode("utf-8")
            if m := re.search(r'modId\s*=\s*"(xaero\w*|\w*fog\w*)"', about):
                sys.exit(f"{f['path']} is {m[1]}, which must not be in a download")


def mod_version(jar):
    with zipfile.ZipFile(jar) as z:
        mods = tomllib.loads(z.read("META-INF/mods.toml").decode("utf-8"))["mods"]
    return next((m["version"] for m in mods if m["modId"] == "magiclives"), "")


REPO = "fuckitscomingout/magiclives-pack"
PUBLISH = """#!/bin/bash
# Publishes FleshCraft {version}: first its release, then the update channel that points to it. Run it in this folder,
# with the GitHub CLI signed in to an account that may write to {repo}.
set -euo pipefail
cd "$(dirname "$0")"
gh release create {tag} -R {repo} --target {commit} --latest=false --title "FleshCraft {version}" --notes-file NOTES.md \\
  FleshCraft-Windows.exe FleshCraft-Mac.zip FleshCraft-Linux.tar.gz {sources}{jar} SHA256SUMS channel/*
gh release view fleshcraft-channel -R {repo} >/dev/null 2>&1 || \\
  gh release create fleshcraft-channel -R {repo} --target {commit} --prerelease --latest=false --title "FleshCraft updates" \\
    --notes "The launcher reads channel.json here to find the current FleshCraft. Nothing to download by hand."
gh release upload fleshcraft-channel -R {repo} channel/channel.json --clobber
echo "FleshCraft {version} is published. Launchers pick it up at their next PLAY."
"""


def main():
    a = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    a.add_argument("--mod", type=Path, required=True); a.add_argument("--window", type=Path); a.add_argument("--version"); a.add_argument("--tag")
    a.add_argument("--out", type=Path, default=LAUNCHER / "dist/downloads"); a.add_argument("--cache", type=Path)
    a.add_argument("--website", type=Path, default=PACK / "website"); a.add_argument("--no-website", action="store_true")
    a.add_argument("--sources", action="store_true"); a.add_argument("--no-build", action="store_true")
    o = a.parse_args()
    has = mod_version(o.mod)
    if o.version and o.version != has:
        sys.exit(f"{o.mod.name} says that it is version {has or 'nothing'}, not {o.version}")
    o.version = has
    tag, dist = o.tag or f"fleshcraft-{o.version}", LAUNCHER / "dist"
    if not re.fullmatch(r"\d+(\.\d+)+", o.version):
        sys.exit(f"the version has to be numbers with dots, like 1.0.0, not {o.version!r}")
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
                        "--system", system, "--mod", o.mod, "--version", o.version] + (["--window", o.window] if o.window else []), check=True)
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
    base = f"https://github.com/{REPO}/releases/download/{tag}/"
    chan, jar = o.out / "channel", o.out / f"magiclives-{o.version}.jar"
    chan.mkdir()
    shutil.copyfile(o.mod, jar)
    kit = json.loads((kits["linux"] / "fleshcraft-files.json").read_text("utf-8"))
    files, urls = [f for f in kit["files"] if f["path"].startswith(("pack/", "licenses/"))], {}
    for f in files:
        if f["sha256"] == digest(o.mod):
            name = jar.name
        else:
            name = re.sub(r"[^A-Za-z0-9._-]", ".", f["path"])
            shutil.copyfile(kits["linux"] / f["path"], chan / name)
        urls[f["path"]] = base + name
    lver = re.search(r'launcherVersion *= *"([\d.]+)"', (LAUNCHER / "main.go").read_text("utf-8"))[1]
    programs = {}
    for key, name, src in (("windows-amd64", "launcher-windows-amd64.exe", dist / "FleshCraft-Launcher.exe"),
                           ("darwin", "launcher-darwin", app / "Contents/MacOS" / app.stem),
                           ("linux-amd64", "launcher-linux-amd64", dist / "FleshCraft-Launcher-Linux")):
        shutil.copyfile(src, chan / name)
        programs[key] = {"url": base + name, "size": (chan / name).stat().st_size, "sha256": digest(chan / name)}
    channel = {k: kit[k] for k in ("format", "version", "minecraft", "forge", "keep", "downloads")}
    channel |= {"files": files, "urls": urls, "launcher": {"version": lver, "programs": programs}}
    (chan / "channel.json").write_text(json.dumps(channel, indent=1) + "\n", "utf-8")
    shutil.rmtree(work)
    if o.sources:
        print("Source code")
        got = [fetch(url, cache / "sources" / name) for name, url in SOURCES.items()]
        with zipfile.ZipFile(o.out / "FleshCraft-Sources.zip", "w") as z:
            z.writestr(entry("READ-ME.txt", False), (LAUNCHER / "licenses/READ-ME.txt").read_bytes())
            for p in got:
                z.writestr(entry(p.name, True), p.read_bytes())
    (o.out / "CONTENTS.txt").write_text("\n".join(said), "utf-8")
    sums = "".join(f"{digest(p)}  {p.name}\n" for p in sorted(o.out.iterdir()) if p.name.startswith("FleshCraft-") or p == jar)
    (o.out / "SHA256SUMS").write_text(sums, "utf-8")
    (o.out / "NOTES.md").write_text(f"FleshCraft {o.version}, for Minecraft {pack['versions']['minecraft']} with Forge.\n\n"
        "Players: download the file for your computer from the FleshCraft site and open it. Launchers that are already "
        "installed update themselves when you press PLAY.\n\n"
        f"Servers: put `{jar.name}` into the server's `mods` folder, in place of the older FleshCraft jar.\n\n"
        "`FleshCraft-Sources.zip` holds the source code that the licenses of the parts inside ask for. "
        "`SHA256SUMS` has the checksums. The `pack.*`, `licenses.*`, `launcher-*` and `channel.json` files are for the "
        "launcher's updates.\n", "utf-8")
    # GitHub rewrites other characters in the names of release files, and a release cannot hold two files of one name
    names = [p.name for p in o.out.iterdir() if p.is_file() and p.name.startswith(("FleshCraft-", "SHA256SUMS")) or p == jar] + [p.name for p in chan.iterdir()]
    for n in names:
        if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", n):
            sys.exit(f"{n} is not a name GitHub keeps as it is")
    if len(set(names)) != len(names):
        sys.exit("two release files would have the same name")
    commit = subprocess.run(["git", "-C", PACK, "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    (o.out / "PUBLISH.sh").write_text(PUBLISH.format(version=o.version, tag=tag, repo=REPO, jar=jar.name, commit=commit,
                                                     sources="FleshCraft-Sources.zip " if o.sources else ""), "utf-8")
    (o.out / "PUBLISH.sh").chmod(0o755)
    if not o.no_website:
        body = json.dumps({"version": o.version, "minecraft": pack["versions"]["minecraft"], "downloads": config}, indent=2)
        (o.website / "config.js").write_text("// The only place with the version, the addresses, the sizes and the checksums of the downloads.\n"
                                             f"// launcher/tools/make-downloads.py writes this file.\nexport const config = {body};\n", "utf-8")
        shutil.copyfile(LAUNCHER / "licenses/READ-ME.txt", o.website / "licenses.txt")
    print(sums, end="")


main()
