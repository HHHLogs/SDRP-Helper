"""Run the scripts extracted from the public place with a headless Luau adapter."""
from pathlib import Path
from tempfile import TemporaryDirectory
from xml.etree import ElementTree
import subprocess
import sys

root = ElementTree.parse(sys.argv[1] if len(sys.argv) > 1 else "dist/AutoRoute.rbxlx")
scripts = {}
for properties in root.findall(".//Properties"):
    source = properties.findtext("ProtectedString[@name='Source']")
    if source:
        scripts[properties.findtext("string[@name='Name']")] = source
code = Path(__file__).with_name("place.luau").read_text()
for name in ("RouteCore", "RouteMap", "RouteServer", "RouteClient"):
    code = code.replace("-- INSERT " + name, scripts[name])
with TemporaryDirectory() as folder:
    path = Path(folder) / "place.luau"
    for case in ["full", "holes", "hidden"]:
        path.write_text(f'local testCase="{case}"\n' + code)
        subprocess.run(["luau", str(path)], timeout=30, check=True)
