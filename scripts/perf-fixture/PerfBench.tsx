import { Canvas, mount } from "nsgo";
import { frame } from "interlude/perfbench";
import { paintArtwork } from "../../nativeui/artwork";
// The same draw function, data, dimensions and event sequence used for both revisions.
mount(()=><Canvas testID="perf-canvas" style={{width:"100%",height:"100%"}} draw={(c,b)=>paintArtwork(c,b,frame())}/>);
