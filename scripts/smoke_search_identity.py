"""Exercise search context on the real 390×844 Go UI; no music sites are called."""
import os
from pathlib import Path
import subprocess
import sys

from playwright.sync_api import sync_playwright
from smoke_connected import WIRE

WIRE = WIRE.replace(
    "if(p.action==='youtube-search')resp.result={videos:[{id:'M7lc1UVf-VE',title:'<img src=x onerror=boom()> ambient',channel:'Fixture'}]};",
    """if(p.action==='youtube-search'||p.action==='netease-search'){
        const row={id:'M7lc1UVf-VE',title:p.text,channel:'Offline test'};
        resp.result=p.action==='youtube-search'?{videos:[row]}:{tracks:[row]};
        (window.pendingResults??={})[p.text]=()=>{emit(resp);delete pendingResults[p.text]};
        return;
    }""",
)

def smoke(page, url):
    page.add_init_script(WIRE)
    page.goto(url)
    page.wait_for_function("messages.some(m=>m.type==='ready')")
    page.evaluate("full.providers.open('search')")
    def choose(name):
        page.locator(f'#stack [data-provider={name}]').tap()
    def submit(query):
        page.locator('#provider-search-form input').fill(query)
        page.locator('#provider-search-form button').tap()
        page.wait_for_function("q=>typeof window.pendingResults?.[q]==='function'", arg=query)
    def deliver(query):
        page.evaluate("q=>pendingResults[q]()", query)
    def results():
        return page.locator('#stack .p-result strong')

    choose('youtube')
    submit('只来自 YouTube 的旧响应')
    choose('netease')
    page.get_by_role('heading', name='网易云音乐搜索').wait_for()
    deliver('只来自 YouTube 的旧响应')
    submit('网易云最新响应')
    deliver('网易云最新响应')
    results().get_by_text('网易云最新响应').wait_for()
    assert results().all_text_contents()==['网易云最新响应']

    choose('youtube')
    submit('重复搜索旧响应')
    submit('重复搜索新响应')
    deliver('重复搜索新响应')
    results().get_by_text('重复搜索新响应').wait_for()
    deliver('重复搜索旧响应')
    assert results().all_text_contents()==['重复搜索新响应']

    submit('离页旧响应')
    choose('netease')
    choose('youtube')
    deliver('离页旧响应')
    submit('返回后的新响应')
    deliver('返回后的新响应')
    results().get_by_text('返回后的新响应').wait_for()
    assert results().all_text_contents()==['返回后的新响应']

if __name__=='__main__':
    server=subprocess.Popen([sys.argv[1],'-style','sun','-assets',str(Path('resources').resolve())],
                            stdout=subprocess.PIPE,text=True)
    try:
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.environ.get('INTERLUDE_CHROMIUM'),
                                       args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu'])
            page=browser.new_page(viewport={'width':390,'height':844},is_mobile=True,has_touch=True)
            page.set_default_timeout(6500)
            smoke(page,server.stdout.readline().strip())
            browser.close()
        print('search identity: switching source, overlapping requests and revisiting have no stale results')
    finally:
        server.terminate()
        server.wait(timeout=5)
