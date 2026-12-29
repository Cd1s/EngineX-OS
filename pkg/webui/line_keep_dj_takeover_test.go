package webui

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// During LINE restore, explicit CUE/jog input must cancel the position keeper even while Engine's initial PlayState is ignored.
func TestLineKeepCueAndJogTakeoverDuringLanding(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	path := filepath.Join("..", "..", "tools", "ui-mod", "build_packs.py")
	script := `const assert=require("node:assert/strict");
const qml=require("node:fs").readFileSync(process.argv[1],"utf8");
function extract(name) {
    const start=qml.indexOf("\tfunction "+name+"(");
    assert(start>=0,name);
    const end=qml.indexOf("\n\t}",start);
    assert(end>start,name);
    return qml.slice(start,end+3);
}
const source=["scLineKeepDjActs","scLineKeepDj","scLineKeepTick"].map(extract).join("\n");
function simulate(action,stage,elapsed) {
    const events=[];
    const e={phase:"seek",landed:1000,net:"song",norm:.3,until:2200,seeks:1,settled:false};
    const scLineKeepDeck={1:e},root={scTr:()=>({state:false})},scLineKeepTimer={stop:()=>{}};
    const scLineKeepGet=(d,p)=>({
        "/PlayState":{state:action==="play"},"/Track/CueAction":{value:action==="cue"?1:0},
        "/ExternalScratchWheelTouch":{state:action==="touch"},"/Track/TrackLength":{unnormalized:4800000},
        "/Track/SampleRate":{value:48000},"/Track/SongAnalyzed":{state:true},"/Track/CuePosition":{unnormalized:0}
    }[p]||{});
    const scLineKeepRelease=(d,e,t)=>{events.push("release");delete scLineKeepDeck[d]};
    const scLineKeepSeek=()=>events.push("seek"),scLineKeepLoaded=()=>true,
        scLineKeepHeld=()=>({net:"song",norm:.2}),scLineKeepName=n=>n,
        scLineKeepAnalysed=()=>{},scLineKeepDrop=()=>events.push("drop");
    const run=new Function("scLineKeepDeck","root","scLineKeepTimer","scLineKeepGet","scLineKeepRelease",
        "scLineKeepSeek","scLineKeepLoaded","scLineKeepHeld","scLineKeepName","scLineKeepAnalysed","scLineKeepDrop",
        "stage","elapsed",source+"\n"+
        'if(stage==="signal") scLineKeepDj(1,1000+elapsed); else scLineKeepTick(1000+elapsed);');
    run(scLineKeepDeck,root,scLineKeepTimer,scLineKeepGet,scLineKeepRelease,scLineKeepSeek,
        scLineKeepLoaded,scLineKeepHeld,scLineKeepName,scLineKeepAnalysed,scLineKeepDrop,stage,elapsed);
    return events;
}
for (const action of ["cue","touch","play","none"]) for (const stage of ["signal","tick"]) for (const elapsed of [100,400]) {
    const want=action==="cue"||action==="touch"||action==="play"&&elapsed>300?
        ["release"]:stage==="tick"?["seek"]:[];
    assert.deepEqual(simulate(action,stage,elapsed),want,action+" "+stage+" "+elapsed);
}
console.log("16 LINE landing cases passed");`
	if out, err := exec.Command(node, "-e", script, path).CombinedOutput(); err != nil {
		t.Fatalf("%s (%v)", out, err)
	}
}
