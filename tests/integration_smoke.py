"""Exercise a separate temporary Clippy server using synthetic clipboard data only."""
import argparse
import base64
import json
import pathlib
import socket
import sqlite3
import subprocess
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request

parser = argparse.ArgumentParser()
parser.add_argument('--binary', default='go-backend/clippy-server')
args = parser.parse_args()
binary = str(pathlib.Path(args.binary).resolve())
with tempfile.TemporaryDirectory(prefix='clippy-smoke-') as root:
    root = pathlib.Path(root)
    # Exercise migration of the previous schema as well as a clean startup.
    db = sqlite3.connect(root / 'clippy.db')
    db.execute('''CREATE TABLE items (id INTEGER PRIMARY KEY AUTOINCREMENT,
        content TEXT NOT NULL, content_type TEXT DEFAULT 'text', image_path TEXT,
        content_hash TEXT DEFAULT '', tags TEXT DEFAULT '', pinned INTEGER DEFAULT 0,
        hot_count INTEGER DEFAULT 0, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)''')
    db.execute("INSERT INTO items(content) VALUES ('legacy migration fixture')")
    db.commit()
    db.close()
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        port = sock.getsockname()[1]
    process = subprocess.Popen([binary, '-port', str(port), '-data', str(root),
                                '-images', str(root / 'images'), '-native-capture'],
                               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        base = f'http://127.0.0.1:{port}'
        deadline = time.monotonic() + 15
        token = ''
        while time.monotonic() < deadline:
            try:
                token = (root / 'api_token').read_text().strip()
                urllib.request.urlopen(base + '/api/health', timeout=1).close()
                break
            except (OSError, urllib.error.URLError):
                if process.poll() is not None:
                    raise AssertionError('temporary server exited before becoming ready')
                time.sleep(.1)
        else:
            raise AssertionError('temporary server did not become ready')

        def request(method, path, data=None, authorized=True):
            headers = {'Content-Type': 'application/json'}
            if authorized:
                headers['X-Clippy-Token'] = token
            req = urllib.request.Request(base + path, method=method, headers=headers,
                                         data=None if data is None else json.dumps(data).encode())
            try:
                with urllib.request.urlopen(req, timeout=5) as res:
                    raw = res.read()
                    return res.status, json.loads(raw) if raw else {}
            except urllib.error.HTTPError as err:
                return err.code, {}

        def ok(method, path, data=None):
            status, body = request(method, path, data)
            assert 200 <= status < 300, (method, path, status)
            return body

        assert ok('GET', '/api/clips?q=legacy')['count'] == 1
        original = '  func sample() {\n\treturn 42\n  }\n\n'
        capture = dict(content=original, content_type='code', source_app='test.clippy.editor',
                       source_app_name='Test Editor', html_content='<pre>sample</pre>',
                       rtf_data=base64.b64encode(b'{\\rtf1 sample}').decode())
        assert request('POST', '/api/capture', capture, authorized=False)[0] == 401
        item = ok('POST', '/api/capture', capture)
        clip_id = item['id']
        results = ok('GET', '/api/clips?' + urllib.parse.urlencode({'q': 'sample', 'source': 'test.clippy.editor', 'type': 'text'}))
        saved = results['clips'][0]
        assert saved['content'] == original
        assert saved['source_app_name'] == 'Test Editor'
        assert saved['html_content'] == capture['html_content']
        assert saved['rtf_data'] == capture['rtf_data']
        assert ok('GET', '/api/clips?source=nonexistent')['count'] == 0
        assert any(s['bundle_id'] == 'test.clippy.editor' for s in ok('GET', '/api/clips/sources')['sources'])
        ok('PUT', f'/api/clips/{clip_id}/snippet', {'title': 'Sample snippet', 'group_name': 'Testing'})
        snippets = ok('GET', '/api/clips?snippets=1')['clips']
        assert snippets[0]['title'] == 'Sample snippet' and snippets[0]['pinned']
        ok('DELETE', f'/api/clips/{clip_id}')
        assert ok('GET', '/api/clips?q=sample')['count'] == 0
        assert request('POST', f'/api/clips/{clip_id}/copy')[0] >= 400
        ok('POST', f'/api/clips/{clip_id}/restore')
        assert ok('GET', '/api/clips?snippets=1')['clips'][0]['id'] == clip_id
        ok('POST', '/api/pause', {'minutes': 1})
        assert ok('POST', '/api/capture', capture).get('skipped') is True
        ok('POST', '/api/resume')
        settings = ok('GET', '/api/settings')
        settings['ignored_apps'] = ['test.clippy.editor']
        ok('PUT', '/api/settings', settings)
        assert ok('POST', '/api/capture', capture).get('reason') == 'ignored'
        settings['ignored_apps'] = []
        ok('PUT', '/api/settings', settings)
        png = base64.b64encode(base64.b64decode('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jY9kAAAAASUVORK5CYII=')).decode()
        image = ok('POST', '/api/capture', dict(content='[图片]\nOCR fixture', content_type='image',
                   image_data=png, source_app='test.clippy.images', source_app_name='Test Images'))
        image_id = image['id']
        image_path = root / 'images' / pathlib.Path(image['image_path']).name
        assert image_path.exists()
        ok('DELETE', f'/api/clips/{image_id}')
        assert image_path.exists(), 'undo must preserve image resource'
        ok('POST', f'/api/clips/{image_id}/restore')
        assert ok('GET', '/api/clips?type=image')['count'] == 1
        ok('DELETE', f'/api/clips/{image_id}')
        ok('DELETE', '/api/clips/recent?minutes=5')
        assert request('POST', f'/api/clips/{image_id}/restore')[0] >= 400
        assert not image_path.exists(), 'privacy cleanup must remove trashed image too'
        assert ok('GET', '/api/clips')['count'] == 0
        print('PASS: legacy migration, native capture/auth/privacy, original formats, filters/sources, snippets, undo/image resources, permanent cleanup')
    finally:
        process.terminate()
        try:
            process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
