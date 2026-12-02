import importlib.util
import pathlib
import plistlib
import subprocess
import tempfile
import unittest
import json

spec = importlib.util.spec_from_file_location('release_manifest', pathlib.Path(__file__).parents[1]/'scripts/release_manifest.py')
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

class ReleaseManifestTests(unittest.TestCase):
    def test_rejects_dirty_stale_or_unverified_bundles(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            def git(*args):
                return subprocess.check_output(['git','-C',str(root),*args],stderr=subprocess.DEVNULL,text=True).strip()
            git('init');git('config','user.name','Fixture');git('config','user.email','fixture@example.invalid')
            (root/'source').write_text('source');git('add','source');git('commit','-m','fixture')
            commit=git('rev-parse','HEAD');git('tag','v-test')
            app=root/'.git/app';(app/'Contents').mkdir(parents=True)
            dmg=root/'.git/test.dmg';dmg.write_bytes(b'synthetic installer')
            report=root/'.git/verification.json';report.write_text(json.dumps({'commit':commit,'status':'passed'}))
            info={'CFBundleShortVersionString':'1.3.1','ClippySourceCommit':commit,'ClippySourceDirty':'false'}
            def write(): (app/'Contents/Info.plist').write_bytes(plistlib.dumps(info))
            def run(): return module.manifest(root,app,dmg,'v-test',report)
            write();self.assertEqual(run()['commit'],commit)
            info['ClippyBuildArchitecture']='x86_64';write();self.assertEqual(run()['architecture'],'x86_64')
            (root/'untracked').write_text('not included')
            with self.assertRaisesRegex(ValueError,'clean'):run()
            (root/'untracked').unlink();info['ClippySourceCommit']='stale';write()
            with self.assertRaisesRegex(ValueError,'rebuild'):run()
            info['ClippySourceCommit']=commit;write();report.write_text('{}')
            with self.assertRaisesRegex(ValueError,'Verification'):run()

if __name__=='__main__':unittest.main()
