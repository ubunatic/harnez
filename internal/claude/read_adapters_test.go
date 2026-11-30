package claude

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Exercise generated adapters, including their real child-process JSON boundary.
// This is a contract canary, not a claim that a live agent loaded the plugin.
func TestReadAdaptersRuntimeCanary(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable")
	}
	dir := t.TempDir()
	files := map[string]string{
		"opencode.ts": openCodeDistillAdapter,
		"harnez": `#!/usr/bin/env node
let input="";
process.stdin.on("data", data => input+=data);
process.stdin.on("end", () => {
  const request=JSON.parse(input);
  if (process.argv[2]!=="distill" || process.argv[3]!=="read" || request.text!=="original") process.exit(2);
  process.stdout.write(JSON.stringify({text:"bounded",truncated:true}));
});
`,
		"canary.mjs": `import assert from "node:assert/strict";
import { HarnezDistillPlugin } from "./opencode.ts";
delete process.env.HARNEZ_READ_AUTOPIPE;
process.env.HARNEZ_READ_AUTOPIPE="1";
const plugin=await HarnezDistillPlugin({});
const output={output:"original",title:"source",metadata:{sentinel:1}};
await plugin["tool.execute.after"]({tool:"read",args:{filePath:"sample.go"}},output);
assert.equal(output.output,"bounded");
assert.equal(output.metadata.sentinel,1);
assert.equal(output.title,"source");
console.log("read adapter contract canary passed");
`,
	}
	for name, content := range files {
		mode := os.FileMode(0600)
		if name == "harnez" {
			mode = 0700
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(node, "--experimental-strip-types", filepath.Join(dir, "canary.mjs"))
	cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated adapter runtime canary: %v\n%s", err, output)
	}
}
