"""Package the site and a self-contained offline copy; no network at runtime."""
import base64
import hashlib
from pathlib import Path
import shutil

root = Path(__file__).resolve().parents[1]
dist = root / "dist"
for name in ("index.html", "app.js", "style.css"):
    shutil.copyfile(root / "web" / name, dist / name)

def digest(text):
    return "'sha256-" + base64.b64encode(hashlib.sha256(text.encode()).digest()).decode() + "'"

html = (dist / "index.html").read_text(encoding="utf-8")
style = (dist / "style.css").read_text(encoding="utf-8")
runtime = (dist / "wasm_exec.js").read_text(encoding="utf-8")
app = (dist / "app.js").read_text(encoding="utf-8")
payload = 'globalThis.MIHOMO_WASM_BASE64 = "' + base64.b64encode((dist / "converter.wasm").read_bytes()).decode() + '";'
scripts = [payload, runtime, app]
assert all("</script" not in s.lower() for s in scripts)
assert "</style" not in style.lower()
html = html.replace('<link rel="stylesheet" href="style.css">', "<style>" + style + "</style>")
for name in ("wasm_exec.js", "app.js"):
    html = html.replace('<script src="' + name + '" defer></script>', "")
html = html.replace("</body>", "".join("<script>" + s + "</script>" for s in scripts) + "</body>")
html = html.replace("script-src 'self' 'wasm-unsafe-eval'", "script-src 'wasm-unsafe-eval' " + " ".join(map(digest, scripts)))
html = html.replace("style-src 'self'", "style-src " + digest(style))
html = html.replace("connect-src 'self'", "connect-src 'none'")
(dist / "offline.html").write_text(html, encoding="utf-8")
shutil.copyfile(root / "LICENSE", dist / "LICENSE")
print("Offline HTML:", (dist / "offline.html").stat().st_size, "bytes")
