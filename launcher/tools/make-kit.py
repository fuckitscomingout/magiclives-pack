#!/usr/bin/env python3
"""Make FleshCraft-Files: the folder from which the launcher installs FleshCraft.

The shader is not in it: its license forbids handing the file out. The list only says where Modrinth has it.

  make-kit.py --game GAME --archives ARCHIVES --out OUT/FleshCraft-Files [--system mac] [--mod JAR --version 1.0.3 --window JAR]
              [--minecraft PRISM_DATA] [--zip]

To make the downloads for players, use make-downloads.py, which calls this tool.

  GAME        the game folder of an up-to-date FleshCraft (…/instances/MagicLives/.minecraft). The mods are taken from
              there, and each one is checked against the pack's own list.
  ARCHIVES    a folder with the official downloads of Prism Launcher and Java 17, as many systems as you like:
                PrismLauncher-Windows-MinGW-w64-Portable-*.zip   PrismLauncher-macOS-*.zip   PrismLauncher-Linux-Qt6-Portable-*.tar.gz
                OpenJDK17U-jre_x64_windows_*.zip   OpenJDK17U-jre_x64_linux_*.tar.gz   OpenJDK17U-jre_{aarch64,x64}_mac_*.tar.gz
  --system    windows, mac or linux: only what that system needs
  --mod       a FleshCraft mod that is not in the pack's list yet, with its version. It takes the place of the listed one.
  --window    fleshcraft-window-….jar, the first window of the game (see handoff.go). It is made together with the mod, and
              every FleshCraft from 1.0.3 on needs it: without it the game starts in Forge's red window. "none" leaves it out.
  PRISM_DATA  Prism's data folder. Adds Minecraft's own files, so that not even Prism has to fetch them. Such a kit is
              for your own computers only: Minecraft belongs to Mojang and may not be passed on.

This tool reads and writes files on this computer and nothing else.
"""
import argparse, hashlib, json, re, shutil, sys, tomllib, zipfile
from pathlib import Path

ENGINES = {r"PrismLauncher-Windows-MinGW-w64-Portable-([\d.]+)\.zip": "windows-amd64", r"PrismLauncher-macOS-([\d.]+)\.zip": "darwin",
           r"PrismLauncher-Linux-Qt6-Portable-([\d.]+)\.tar\.gz": "linux-amd64"}
JAVAS = {r"OpenJDK17U-jre_x64_windows_hotspot_([\d.]+)_\d+\.zip": "windows-amd64", r"OpenJDK17U-jre_x64_linux_hotspot_([\d.]+)_\d+\.tar\.gz": "linux-amd64",
         r"OpenJDK17U-jre_aarch64_mac_hotspot_([\d.]+)_\d+\.tar\.gz": "darwin-arm64", r"OpenJDK17U-jre_x64_mac_hotspot_([\d.]+)_\d+\.tar\.gz": "darwin-amd64"}

SYSTEMS = {"windows": "windows", "mac": "darwin", "linux": "linux"}


def mod_version(jar):
    """The version that a FleshCraft mod gives itself."""
    with zipfile.ZipFile(jar) as z:
        mods = tomllib.loads(z.read("META-INF/mods.toml").decode("utf-8"))["mods"]
    return next((m["version"] for m in mods if m["modId"] == "magiclives"), "none, this is another mod")


def brings_window(jar):
    """Whether this FleshCraft mod goes on with the picture of a window of its own."""
    with zipfile.ZipFile(jar) as z:
        return any(n.startswith("com/idir/magiclives/transition103/") for n in z.namelist())


def digest(path, kind="sha256"):
    with open(path, "rb") as f:
        return hashlib.file_digest(f, kind).hexdigest()


def main():
    a = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    a.add_argument("--pack", type=Path, default=Path(__file__).resolve().parents[2], help="the pack's repository (default: this one)")
    a.add_argument("--game", type=Path, required=True); a.add_argument("--archives", type=Path, required=True); a.add_argument("--out", type=Path, required=True)
    a.add_argument("--minecraft", type=Path); a.add_argument("--system", choices=SYSTEMS)
    a.add_argument("--mod", type=Path); a.add_argument("--version"); a.add_argument("--window", type=Path); a.add_argument("--zip", action="store_true", help="also write OUT.zip")
    o = a.parse_args()
    if o.out.exists():
        sys.exit(f"{o.out} already exists")
    if bool(o.mod) != bool(o.version):
        sys.exit("--mod and --version belong together")
    if o.mod and (has := mod_version(o.mod)) != o.version:
        sys.exit(f"{o.mod.name} says that it is version {has}, not {o.version}")
    if o.mod and not o.window and brings_window(o.mod):
        sys.exit(f"{o.mod.name} has a window of its own: add --window fleshcraft-window-….jar (or --window none)")
    if o.window and o.window.name != "none" and not re.fullmatch(r"fleshcraft-window-[\d.]+\.jar", o.window.name):
        sys.exit(f"{o.window.name} should be called fleshcraft-window-….jar: the launcher looks for that name")
    pack = tomllib.loads((o.pack / "pack.toml").read_text("utf-8"))
    kit = {"format": 1, "version": o.version or pack["version"], "minecraft": pack["versions"]["minecraft"], "forge": pack["versions"]["forge"], "keep": [], "engine": {}, "java": {}, "downloads": [], "files": []}
    problems = []

    def add(source, name):
        to = o.out / name
        to.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, to)
        kit["files"].append({"path": name, "size": to.stat().st_size, "sha256": digest(to)})

    for f in tomllib.loads((o.pack / pack["index"]["file"]).read_text("utf-8"))["files"]:
        name = f["file"]
        if "/" not in name:
            continue  # the pack's own read-me files
        if f.get("alias") == "packwiz-installer-bootstrap.jar":
            continue  # installs nothing, see the note in index.toml
        source, want, kind = o.pack / name, f["hash"], "sha256"
        if f.get("metafile"):
            meta = tomllib.loads(source.read_text("utf-8"))
            name = f"{Path(name).parent.as_posix()}/{meta['filename']}"
            if name.startswith("shaderpacks/"):
                get = meta["download"]
                if get["hash-format"] != "sha512" or not get["url"].startswith("https://cdn.modrinth.com/"):
                    problems.append(f"not a Modrinth download: {f['file']}")
                kit["downloads"].append({"path": name, "name": meta["name"], "url": get["url"], "sha512": get["hash"]})
                continue
            source, want, kind = o.game / name, meta["download"]["hash"], meta["download"]["hash-format"]
            if o.mod and f["file"] == "mods/magiclives.pw.toml":
                name = f"mods/magiclives-{o.version}+{kit['minecraft']}-forge.jar"
                source, want, kind = o.mod, digest(o.mod), "sha256"
        if not source.is_file():
            problems.append(f"missing: {source}")
        elif digest(source, kind) != want:
            problems.append(f"not the version the pack asks for: {source}")
        else:
            add(source, f"pack/{name}")
            if f.get("preserve"):
                kit["keep"].append(name)
    if o.window and o.window.name != "none":
        if o.window.is_file():
            add(o.window, f"pack/mods/{o.window.name}")
        else:
            problems.append(f"missing: {o.window}")
    if problems:
        shutil.rmtree(o.out, ignore_errors=True)
        sys.exit("\n".join(problems) + "\nBring that FleshCraft up to date first.")

    for p in sorted((Path(__file__).resolve().parents[1] / "licenses").iterdir()):
        add(p, f"licenses/{p.name}")

    for p in sorted(o.archives.iterdir()):
        for folder, key, names in (("engine", "engine", ENGINES), ("java", "java", JAVAS)):
            for pattern, system in names.items():
                if o.system and not system.startswith(SYSTEMS[o.system]):
                    continue
                if m := re.fullmatch(pattern, p.name):
                    add(p, f"{folder}/{p.name}")
                    kit[key][system] = {"file": f"{folder}/{p.name}", "version": m[1]}

    if o.minecraft:
        for part in ("meta", "libraries", "assets"):
            for p in sorted((o.minecraft / part).rglob("*")):
                rel = p.relative_to(o.minecraft).as_posix()
                if p.is_file() and not rel.startswith(("assets/skins/", "assets/virtual/")):
                    add(p, f"minecraft/{rel}")
        if (o.minecraft / "metacache").is_file():
            add(o.minecraft / "metacache", "minecraft/metacache")

    (o.out / "fleshcraft-files.json").write_text(json.dumps(kit, indent=1) + "\n", "utf-8")
    size = sum(f["size"] for f in kit["files"]) / 1e6
    print(f"{o.out}: FleshCraft {kit['version']}, {len(kit['files'])} files, {size:.0f} MB")
    print("  engine:", ", ".join(kit["engine"]) or "none", "| java:", ", ".join(kit["java"]) or "none", "| Minecraft's own files:", "yes, for your own computers only" if o.minecraft else "no")
    if o.zip:
        out = o.out.with_name(o.out.name + ".zip")
        with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED, compresslevel=1) as z:
            for p in sorted(o.out.rglob("*")):
                if p.is_file():
                    packed = p.suffix in (".jar", ".zip", ".gz", ".png", ".ogg")
                    z.write(p, f"{o.out.name}/{p.relative_to(o.out).as_posix()}", zipfile.ZIP_STORED if packed else zipfile.ZIP_DEFLATED)
        print(f"  {out}: {out.stat().st_size / 1e6:.0f} MB")


main()
