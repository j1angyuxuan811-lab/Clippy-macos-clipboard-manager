"""Validate source identity and write an auditable local release manifest."""
import hashlib
import json
import pathlib
import plistlib
import subprocess
import sys


def manifest(root, app, dmg, tag, verification):
    def git(*args):
        return subprocess.check_output(['git', '-C', str(root), *args], text=True).strip()
    commit = git('rev-parse', 'HEAD')
    if git('status', '--porcelain'):
        raise ValueError('Release requires a clean, committed working tree')
    if git('rev-parse', tag + '^{commit}') != commit:
        raise ValueError('Release tag must identify the current commit')
    info = plistlib.loads((app / 'Contents/Info.plist').read_bytes())
    if info.get('ClippySourceCommit') != commit or info.get('ClippySourceDirty') != 'false':
        raise ValueError('App was not built from this clean commit; rebuild it')
    checks = json.loads(verification.read_text())
    if checks.get('commit') != commit or checks.get('status') != 'passed':
        raise ValueError('Verification report must pass for this commit')
    return {'version': info['CFBundleShortVersionString'], 'tag': tag, 'commit': commit,
            'architecture': info.get('ClippyBuildArchitecture', 'arm64'), 'signing': 'ad-hoc; not Apple notarized',
            'installer': dmg.name, 'sha256': hashlib.sha256(dmg.read_bytes()).hexdigest(),
            'verification': checks,
            'limitations': ['Structured usability and sustained-use study remain pending; basic external compatibility successes are recorded in docs/COMPATIBILITY.md',
                           'OCR runtime accuracy and environments outside docs/COMPATIBILITY.md remain unverified']}


if __name__ == '__main__':
    try:
        root, app, dmg, tag, verification, output = sys.argv[1:]
        data = manifest(pathlib.Path(root), pathlib.Path(app), pathlib.Path(dmg), tag, pathlib.Path(verification))
        pathlib.Path(output).write_text(json.dumps(data, ensure_ascii=False, indent=2) + '\n')
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
