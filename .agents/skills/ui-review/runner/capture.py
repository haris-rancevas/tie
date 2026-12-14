"""Run in the disposable tie UI image. Each source gets its own container."""
import hashlib
import json
import os
from pathlib import Path
import subprocess as sp
import sys
import time

from PIL import Image, ImageChops, ImageDraw, ImageFont, ImageGrab

ROOT = Path("/results")
CASES = (("explorer", None), ("settings", "ctrl+o"), ("palette", "ctrl+p"))
MODES = ("kitty", "text")
FONT = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"


def command(*args, **kwargs):
    return sp.run(args, check=True, timeout=kwargs.pop("timeout", 30), **kwargs)


def window(proc):
    for _ in range(100):
        if proc.poll() is not None:
            raise RuntimeError("Kitty exited before opening a window")
        found = sp.run(["xdotool", "search", "--onlyvisible", "--class", "TieReview"],
                       capture_output=True, text=True, timeout=3)
        if found.returncode == 0:
            return found.stdout.splitlines()[0]
        time.sleep(0.1)
    raise TimeoutError("Kitty window was not mapped")


def stable_frame(box):
    # Wait for the app to paint, then require three identical nonblank frames.
    time.sleep(0.6)
    previous = None
    same = 0
    for _ in range(35):
        frame = ImageGrab.grab(bbox=box, xdisplay=os.environ["DISPLAY"]).convert("RGB")
        pixels = frame.tobytes()
        same = same + 1 if pixels == previous else 0
        if same >= 2 and frame.getcolors(8) is None:
            return frame
        previous = pixels
        time.sleep(0.12)
    raise TimeoutError("no stable nonblank terminal frame")


def capture(mode, dest):
    env = dict(os.environ, TERM_PROGRAM="kitty", TIE_ICONS="ascii" if mode == "text" else "")
    args = ["kitty", "--config", "NONE", "--class", "TieReview", "--title", "tie review"]
    for setting in ("linux_display_server=x11", "remember_window_size=no",
                    "initial_window_width=120c", "initial_window_height=34c",
                    "font_family=DejaVu Sans Mono", "font_size=12", "cursor_blink_interval=0",
                    "enable_audio_bell=no", "confirm_os_window_close=0"):
        args.extend(["-o", setting])
    args.extend(["/tmp/tie", "/tmp/project"])
    proc = sp.Popen(args, env=env)
    try:
        win = window(proc)
        command("xdotool", "windowfocus", win)
        geom = command("xdotool", "getwindowgeometry", "--shell", win,
                       text=True, capture_output=True).stdout
        g = dict(line.split("=", 1) for line in geom.splitlines() if "=" in line)
        x, y, w, h = (int(g[k]) for k in ("X", "Y", "WIDTH", "HEIGHT"))
        if min(x, y) < 0 or x + w > 2400 or y + h > 1600:
            raise RuntimeError("terminal extends past the virtual display")
        box = (x, y, x + w, y + h)
        command("xdotool", "mousemove", "2390", "1590")
        for case, key in CASES:
            if key:
                command("xdotool", "key", "--clearmodifiers", key)
            frame = stable_frame(box)
            target = dest / f"{mode}-{case}.png"
            frame.save(target)
            print(target, frame.size, hashlib.sha256(target.read_bytes()).hexdigest())
            if not key:
                base = frame
            else:
                if not ImageChops.difference(frame, base).getbbox():
                    raise RuntimeError(f"{key} did not change the explorer")
                command("xdotool", "key", "Escape")
                time.sleep(0.3)
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=3)
        except sp.TimeoutExpired:
            proc.kill()
            proc.wait()


def screenshots():
    project = Path("/tmp/project")
    (project / "src").mkdir(parents=True)
    (project / "src/main.txt").write_text("Nested file\n")
    (project / "notes.txt").write_text("Review fixture\n")
    config = Path.home() / ".config/tie"
    config.mkdir(parents=True, exist_ok=True)
    (config / "settings.json").write_text(json.dumps({"checkForUpdates": False}))
    failed = False
    for mode in MODES:
        try:
            capture(mode, ROOT)
        except Exception as exc:
            print(mode, exc, file=sys.stderr)
            failed = True
    return failed


def review(side):
    Path.home().mkdir(exist_ok=True)
    command("go", "version")
    command("kitty", "--version")
    command("go", "build", "-o", "/tmp/tie", "./cmd/tie", cwd="/source", timeout=600)
    failed = False
    checks = [["xvfb-run", "-a", "-s", "-screen 0 2400x1600x24 -nolisten tcp +extension GLX",
               "python3", __file__, "capture"]]
    if side == "after":
        checks.extend([["go", "vet", "./..."], ["go", "test", "-count=1", "./..."]])
    for args in checks:
        try:
            command(*args, cwd="/tmp" if args[0] == "xvfb-run" else "/source", timeout=600)
        except (sp.CalledProcessError, sp.TimeoutExpired) as exc:
            print(exc, file=sys.stderr)
            failed = True
    return failed


def pairs():
    missing = False
    font = ImageFont.truetype(FONT, 20)
    for mode in MODES:
        for case, _ in CASES:
            name = f"{mode}-{case}.png"
            paths = [ROOT / side / name for side in ("before", "after")]
            if not all(p.is_file() for p in paths):
                print("Missing capture:", [str(p) for p in paths if not p.is_file()])
                missing = True
                continue
            before, after = [Image.open(p).convert("RGB") for p in paths]
            if before.size != after.size:
                print(name, "size mismatch", before.size, after.size)
                missing = True
                continue
            diff = ImageChops.difference(before, after)
            print(name, "changed bounds", diff.getbbox())
            w, h = before.size
            sheet = Image.new("RGB", (w, 2 * (h + 40)), "#20232a")
            draw = ImageDraw.Draw(sheet)
            for i, (label, frame) in enumerate((("Before", before), ("After", after))):
                top = i * (h + 40)
                draw.text((12, top + 8), f"{label}   /   {case}   /   Kitty ({mode} mode)   /   {w}x{h}",
                          fill="white", font=font)
                sheet.paste(frame, (0, top + 40))
            sheet.save(ROOT / name)
    return missing


if __name__ == "__main__":
    action = sys.argv[1]
    if action == "pairs":
        sys.exit(pairs())
    if action == "capture":
        sys.exit(screenshots())
    if action not in ("before", "after"):
        raise SystemExit("expected before, after or pairs")
    sys.exit(review(action))
