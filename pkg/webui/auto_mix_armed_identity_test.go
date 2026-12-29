package webui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A new incoming song (or an unfinished load) must not consume the previous song's plan.
func TestAutoMixArmedIncomingIdentity(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	qml, err := os.ReadFile(filepath.Join("..", "..", "tools", "ui-mod", "auto_mix.qml"))
	if err != nil {
		t.Fatal(err)
	}
	script := `const assert = require("node:assert/strict");
const qml = process.argv[1];
function extract(name) {
    const start = qml.indexOf("\tfunction " + name + "(");
    assert(start >= 0, name);
    const end = qml.indexOf("\n\t}", start);
    assert(end > start, name);
    return qml.slice(start, end + 3);
}
const stands = extract("scAmStands"), armed = extract("scAmArmed");
function simulate(incoming, stage) {
    const events = [];
    const scAm = {out:1, into:2, phase:"armed", song:"old-out", bring:"planned-in",
        heard:{2:{touched:0}}, chosen:1000, theirs:true, ours:{},
        set:stage==="start", sought:stage==="start"?1100:-1, soughtAt:1000,
        looks:0, at:1000, taken:true, inTime:false, unfit:"off",
        plan:{fromMs:3000,toMs:11000}, next:{inMs:1100}, hands:{}};
    const root={scAm};
    const scAmSureLooks=3,scAmShortestMs=5000;
    const scAmUsable=d=>d<3,scAmProp=()=>({state:false}),
        scAmBack=why=>events.push(["abort",why]),scAmPitchBack=()=>{},
        scAmSeek=(d,ms,len)=>events.push(["seek",d,ms]), scAmHand=()=>[],
        scAmPlay=(d,on)=>events.push(["play",d,on]),scAmEqPlaces=()=>["",""],
        scAmFade=what=>events.push(["fade",what]);
    // Loading returns early in scAmKeepBook; touched can still be the old value.
    const run = new Function("scAm", "root", "scAmSureLooks", "scAmShortestMs",
        "scAmUsable", "scAmProp", "scAmBack", "scAmPitchBack", "scAmSeek",
        "scAmHand", "scAmPlay", "scAmEqPlaces", "scAmFade", "incoming", "stage",
        stands + "\n" + armed + "\n" +
        'scAmArmed({plays:true,song:"old-out",pos:stage==="start"?3000:1000,rate:1,bpm:120,own:120,sync:"Off"}, ' +
        '{plays:false,loaded:true,loading:false,song:"planned-in",pos:1100,len:180000,own:120,bpm:120,sync:"Off",...incoming},1100);');
    run(scAm,root,scAmSureLooks,scAmShortestMs,scAmUsable,scAmProp,scAmBack,
        scAmPitchBack,scAmSeek,scAmHand,scAmPlay,scAmEqPlaces,scAmFade,incoming,stage);
    return events;
}
const cases = [
    ["unchanged",{}], ["replacement",{song:"replacement"}],
    ["loading-replacement",{loading:true,song:"replacement"}],
    ["loading-old-path",{loading:true}], ["unloaded",{loaded:false,song:""}],
];
for (const [name,b] of cases) for (const stage of ["seek","start"]) {
    const got=simulate(b,stage);
    const want=name==="unchanged"?(stage==="seek"?[["seek",2,1100]]:
        [["play",2,true],["fade","d1=out:8000:8000&d2=in:8000&apart=1&why=off&bpm=120.0:120.0"]]):
        [["abort","another song on the free deck"]];
    assert.deepEqual(got,want,name+" "+stage);
}
console.log("10 armed state cases passed");`
	if out, err := exec.Command(node, "-e", script, string(qml)).CombinedOutput(); err != nil {
		t.Fatalf("%s (%v)", out, err)
	}
}
