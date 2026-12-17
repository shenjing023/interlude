"""Summarize same-scenario NSGo Canvas samples from compare_canvas_perf.sh."""
from pathlib import Path
import argparse
import json
import re
import statistics

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("traces",type=Path)
p.add_argument("--output",type=Path,required=True)
a=p.parse_args()
lines=re.compile(r"^PERF (\w+) (\w+) n=(\d+) p50_us=([\d.]+) p95_us=([\d.]+) ops_p50=(\d+) ops_p95=(\d+)$",re.M)
def raw(kind):
    rows={}
    for path in sorted(a.traces.glob(kind+"-*.log")):
        for theme,scenario,n,b,c,d,e in lines.findall(path.read_text()):
            rows.setdefault((theme,scenario),[]).append((int(n),float(b),float(c),int(d),int(e)))
    assert len(rows)==21 and all(len(r)==3 for r in rows.values()),(kind,len(rows))
    return rows
b,z=raw("baseline"),raw("optimized")
perf={}
total=[0,0,0.,0.,0.,0.]
for (theme,mode),seed in b.items():
    base_n,base_median,base_p95,base_ops,_=[statistics.median(i) for i in zip(*seed)]
    after_n,after_median,after_p95,after_ops,_=[statistics.median(i) for i in zip(*z[(theme,mode)])]
    assert base_n==after_n
    row={
      "n_per_run_each":base_n,
      "base_ops":base_ops, "optimized_ops":after_ops, "ops_factor":round(base_ops/after_ops,2),
      "base_cpu_p50_ms":round(base_median/1000,3), "optimized_cpu_p50_ms":round(after_median/1000,3),
      "cpu_p50_factor":round(base_median/after_median,2),
      "base_cpu_p95_ms":round(base_p95/1000,3), "optimized_cpu_p95_ms":round(after_p95/1000,3),
      "cpu_p95_factor":round(base_p95/after_p95,2),
    }
    perf.setdefault(theme,{})[mode]=row
    for i,x in enumerate((base_ops,after_ops,base_median,after_median,base_p95,after_p95)):total[i]+=x
aggregate={"base_ops":total[0],"optimized_ops":total[1],"ops_factor":round(total[0]/total[1],2),
 "sum_cpu_p50_ms_factor":round(total[2]/total[3],2),"sum_cpu_p95_ms_factor":round(total[4]/total[5],2)}
output={"baseline":"2c7d21e","workloads":"7 themes × playing/scrub/swipe, equally weighted by workload; three runs; median across repetitions",
 "metric":"Go/TSX synchronous program prep and NSGo Canvas draw list; not Android GPU or full frame timing",
 "aggregate":aggregate,"themes":perf}
a.output.write_text(json.dumps(output,ensure_ascii=False,indent=2)+"\n")
print(json.dumps(aggregate,ensure_ascii=False))
for theme,workloads in perf.items():
    for mode,r in workloads.items():
        print(f"{theme:7s} {mode:7s} ops {r['base_ops']:5d} -> {r['optimized_ops']:4d} {r['ops_factor']:6.2f}x   CPU p50 {r['cpu_p50_factor']:6.2f}x p95 {r['cpu_p95_factor']:6.2f}x")
