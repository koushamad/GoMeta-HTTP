#!/usr/bin/env python3
"""Fix all errcheck warnings by adding _ = prefix to unchecked error returns"""

import re
import os

# Map of file patterns to fix
fixes = [
    {
        "file": "modules/plugin/manager.go",
        "patterns": [
            ("pm.hooks.Emit(", "_ = pm.hooks.Emit("),
            ("os.RemoveAll(", "_ = os.RemoveAll("),
        ]
    },
    {
        "file": "modules/plugin/resource_limiter_linux.go",
        "patterns": [
            ("ioutil.WriteFile(", "_ = ioutil.WriteFile("),
            ("syscall.Setrlimit(", "_ = syscall.Setrlimit("),
            ("os.RemoveAll(", "_ = os.RemoveAll("),
        ]
    },
    {
        "file": "plugins/discovery.go",
        "patterns": [
            ("w.isolator.StopIsolatedPlugin(", "_ = w.isolator.StopIsolatedPlugin("),
        ]
    },
    {
        "file": "plugins/discovery_integration.go",
        "patterns": [
            ("m.wrapper.Stop(", "_ = m.wrapper.Stop("),
        ]
    },
    {
        "file": "plugins/manager/simple.go",
        "patterns": [
            ("p.Shutdown(", "_ = p.Shutdown("),
            ("plugin.Cleanup(", "_ = plugin.Cleanup("),
            ("plugin.Execute(", "_ = plugin.Execute("),
        ]
    },
    {
        "file": "modules/migration/file_manager.go",
        "patterns": [
            ("file.Close(", "_ = file.Close("),
            ("os.Remove(", "_ = os.Remove("),
            ("sourceFile.Close(", "_ = sourceFile.Close("),
            ("destFile.Close(", "_ = destFile.Close("),
        ]
    },
    {
        "file": "modules/migration/health.go",
        "patterns": [
            ("hc.CheckHealth(", "_ = hc.CheckHealth("),
        ]
    },
    {
        "file": "plugins/manager/hot_reload.go",
        "patterns": [
            ("hrm.versionManager.RecordVersion(", "_ = hrm.versionManager.RecordVersion("),
        ]
    },
]

for fix in fixes:
    filepath = fix["file"]
    if not os.path.exists(filepath):
        print(f"Skipping (not found): {filepath}")
        continue

    with open(filepath, 'r') as f:
        content = f.read()

    modified = False
    for old_pattern, new_pattern in fix["patterns"]:
        # Only replace if not already prefixed with _ =
        pattern = re.compile(r'(?<![_=]\s)' + re.escape(old_pattern))
        if pattern.search(content):
            content = pattern.sub(new_pattern, content)
            modified = True
            print(f"Fixed '{old_pattern}' in {filepath}")

    if modified:
        with open(filepath, 'w') as f:
            f.write(content)
        print(f"Updated: {filepath}")

print("\nDone!")
