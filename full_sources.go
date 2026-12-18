package main

import (
	"strconv"
	"strings"

	"rsc.io/qr"
)

func (a *nativeApp) resumeAuth() {
	if a.ncmSession.Valid() {
		a.verifyNeteaseSession()
	}
}

func (a *nativeApp) authorization(kind string) {
	switch kind {
	case "auth-start":
		a.startNeteaseQR()
	case "auth-status":
		a.pollNeteaseQR(true)
	case "auth-save-qr":
		a.saveAuthQR()
	case "auth-cancel":
		a.cancelNeteaseQR()
	case "auth-logout":
		a.logoutNetease()
	}
}

func authQR(raw string) string {
	code, e := qr.Encode(raw, qr.M)
	if e != nil {
		return ""
	}
	var b strings.Builder
	b.Grow(code.Size*code.Size + 8)
	b.WriteString(strconv.Itoa(code.Size))
	b.WriteByte(':')
	for y := 0; y < code.Size; y++ {
		for x := 0; x < code.Size; x++ {
			if code.Black(x, y) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

func accountAction(route string) string {
	switch route {
	case "cloud":
		return "netease-my"
	case "recommend":
		return "netease-recommend"
	case "daily":
		return "netease-daily"
	}
	return ""
}

func (a *nativeApp) reloadAccount(route string) {
	if a.authStatus == "connected" && a.ncmSession.Valid() {
		a.fetchAccount(accountAction(route), "")
	}
}

func (a *nativeApp) fetchAccount(kind, arg string) {
	if kind == "" || a.authBusy {
		return
	}
	if a.ncmSession.Valid() && a.authStatus == "connected" {
		a.fetchNeteaseAccount(kind, arg)
		return
	}
	a.fail("请先登录网易云音乐")
}

func (a *nativeApp) resetSearch() {
	a.searchEpoch++
	a.searchBusy = false
	a.searchRows = nil
	a.filter = "netease"
}

func (a *nativeApp) search(raw, filter string, _ bool) {
	q := strings.TrimSpace(raw)
	if q == "" {
		a.fail("请输入歌曲名或歌手名")
		return
	}
	if len([]rune(q)) > 100 {
		a.fail("搜索词过长")
		return
	}
	a.searchEpoch++
	epoch := a.searchEpoch
	a.searchRows = nil
	a.query, a.filter = q, "netease"
	a.searchBusy = false
	a.problem = ""
	a.notice = ""
	if a.route == "search" {
		a.navTo("result")
	} else {
		a.route = "result"
	}
	if !a.ncmSession.Valid() {
		a.fail("请先扫码登录网易云音乐后再搜索")
		return
	}
	a.searchNeteaseDirect(q, "netease", epoch)
}
