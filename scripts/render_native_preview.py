"""Turn the original NSGo smoke-test captures into a two-up phone-sized review PDF."""
from pathlib import Path
import argparse

from reportlab.lib import colors
from reportlab.lib.pagesizes import A4
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.cidfonts import UnicodeCIDFont
from reportlab.pdfgen import canvas

THEMES = ["逐日","倒带","星环","调频","海风","月轨","磁带"]
PAGES = [
    ("home","首页"),("list","歌单详情"),("likes","我喜欢的音乐"),("recent","最近播放"),
    ("search","搜索首页"),("result","搜索结果"),("empty","搜索无结果"),("player","正在播放"),
    ("lyrics","滚动歌词"),("queue","播放队列"),("source","会员曲换源"),("fallback","备用来源播放"),
    ("blocked","暂无可用来源"),("song","歌曲操作"),("add","添加到歌单"),("create","新建歌单"),
    ("settings","设置与账号"),("plugins","备用来源管理"),("login","网易云授权"),("local","本地曲库"),
    ("import","文件导入与提取"),("cloud","个人网易云歌单"),("recommend","推荐歌单"),("daily","每日推荐"),
    ("connection","连接间奏服务"),
]

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("captures",type=Path)
    parser.add_argument("output",type=Path)
    args=parser.parse_args()
    pdfmetrics.registerFont(UnicodeCIDFont("STSong-Light"))
    c=canvas.Canvas(str(args.output),pagesize=A4,pageCompression=1)
    c.setTitle("间奏 0.6.0 | 七款主题与 25 页运行预览")
    c.setAuthor("Interlude")
    w,h=A4
    paper=colors.HexColor("#171d21")
    warm=colors.HexColor("#f5dfbd")
    faint=colors.HexColor("#acb9b8")
    accent=colors.HexColor("#ffc194")
    groups=[
        ("PLAYER THEMES","七款原生播放器",[(name,f"theme-{i+1}-{name}.jpg") for i,name in enumerate(THEMES)]),
        ("APP PAGES","完整页面与状态",[(title,"page-"+key+".jpg") for key,title in PAGES]),
    ]
    n=0
    for slug,group,items in groups:
        for i in range(0,len(items),2):
            n+=1
            c.setFillColor(paper);c.rect(0,0,w,h,stroke=0,fill=1)
            c.setFillColor(accent);c.setFont("Helvetica",10);c.drawString(33,h-36,"INTERLUDE / "+slug)
            c.setFillColor(warm);c.setFont("STSong-Light",33);c.drawString(33,h-77,group)
            c.setStrokeColor(colors.HexColor("#444f4e"));c.line(33,h-91,w-33,h-91)
            for j,(title,file) in enumerate(items[i:i+2]):
                x=34+j*270
                c.setFillColor(warm);c.setFont("STSong-Light",19);c.drawString(x,h-124,title)
                c.drawImage(str(args.captures/file),x,h-700,248,536,mask="auto",preserveAspectRatio=True)
                c.setFillColor(faint);c.setFont("Helvetica",9);c.drawString(x,h-724,f"{i+j+1:02d} / {len(items):02d}   ·   390 × 844")
            if len(items[i:i+2])==1:
                c.setFillColor(accent);c.setFont("STSong-Light",16);c.drawString(304,h-175,"在间奏，先好好听歌。")
            c.setFillColor(faint);c.setFont("STSong-Light",11)
            c.drawString(34,54,"NSGo 同源构建 · 手机尺寸网页实测截图 · 非 Android 真机录屏")
            c.setFont("Helvetica",11);c.drawRightString(w-33,54,f"{n:02d}")
            c.showPage()
    c.save()

if __name__=="__main__":
    main()
