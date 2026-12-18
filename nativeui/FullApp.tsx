import { Animated, List, Scroll, Text, View, cleanup, computed, effect, mount, reduceMotion, safeAreaInsets, signal, untracked } from "nsgo";
import type { YNode } from "nsgo";
import { action, keyboardHeight, nav, readScreen, tab } from "interlude/full";
import type { nativeScreen } from "interlude/full";
import inkFamily from "../resources/fonts/sun-ink.woff";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import { NativePlayer } from "./NativePlayer";
import { Btn, Caption, Home, Note, PlaylistCard, PlaylistGrid, Row, Track } from "./LibraryUI";
import { SearchBox } from "./SearchBox";
import { MiniPlayer } from "./components/MiniPlayer";
import { ConfirmDialog, SheetOverlay } from "./components/Sheets";
import { ash, colors, dark, paper, row, tint } from "./tokens";

const sections: Record<string, [string, string]> = {
  home: ["间奏", "INTERLUDE"],
  list: ["歌单详情", "PLAYLIST"],
  likes: ["我喜欢的音乐", "FAVORITES"],
  search: ["搜索", "SEARCH"],
  result: ["搜索", "SEARCH"],
  empty: ["搜索", "SEARCH"],
  settings: ["设置", "SETTINGS"],
  cloud: ["我的网易云歌单", "CLOUD LIBRARY"],
  recommend: ["推荐歌单", "RECOMMENDED"],
  daily: ["每日推荐", "DAILY PICKS"],
};

const emptyCopy: Record<string, [string, string]> = {
  likes: ["还没有喜欢的歌", "在播放器里点亮爱心，歌曲就会留在这里并自动加入播放队列。"],
  list: ["歌单里还没有歌", "这张歌单目前没有可显示的曲目。"],
  cloud: ["账号下还没有歌单", "可以先听听推荐歌单。"],
  recommend: ["暂时没有推荐歌单", "试试搜索歌名或歌手。"],
  daily: ["今天还没有推荐", "试试搜索歌名或歌手。"],
};

const tabs: [Glyph, string][] = [
  ["home", "首页"],
  ["search", "搜索"],
  ["settings", "设置"],
];

function Settings(p: { s: nativeScreen; accent: string; onClearCache: () => void }) {
  const general = () => p.s.rows?.filter((x) => x.action !== "theme") || [];
  return (
    <View style={{ gap: 12 }}>
      <Caption label="单手操作" />
      <View style={{ ...row, gap: 8, justifyContent: "flex-start" }}>
        <Btn id="hand-right" label="右手操作" shade={p.accent} on={!p.s.leftHand} run={() => action("hand", "right")} />
        <Btn id="hand-left" label="左手镜像" shade={p.accent} on={!!p.s.leftHand} run={() => action("hand", "left")} />
      </View>
      <View>
        {general().map((d, i) => (
          <Row
            data={d}
            index={i}
            accent={p.accent}
            onPress={
              d.id === "cache"
                ? () => {
                    if ((p.s.cacheCount || 0) > 0) p.onClearCache();
                    else action("clear-cache", "");
                  }
                : undefined
            }
          />
        ))}
      </View>
      {!!p.s.appVersion && (
        <View testID="settings-version" style={{ ...row, paddingTop: 14, paddingHorizontal: 2 }}>
          <Text style={{ color: colors.muted, fontSize: 12.5 }}>版本</Text>
          <Text style={{ color: ash, fontSize: 12.5, fontFamily: "monospace" }}>{p.s.appVersion}</Text>
        </View>
      )}
    </View>
  );
}

function Body(p: { s: nativeScreen; accent: string; onClearCache: () => void }) {
  const s = () => p.s;
  const route = computed(() => s().route || "home");
  const searchPage = computed(() => ["search", "result", "empty"].includes(route()));
  const gridPage = computed(() => route() === "recommend" || route() === "cloud");
  const records = () => s().tracks || [];
  const entries = () => s().rows || [];
  const listEntries = () => (gridPage() ? entries().filter((d) => d.action === "list") : []);
  const otherEntries = () => (gridPage() ? entries().filter((d) => d.action !== "list") : entries());
  const empty = () => emptyCopy[route()];
  const vacant = () => !!empty() && !records().length && !s().busy && !s().problem && entries().length === 0;

  return (
    <View style={{ paddingHorizontal: 20, paddingBottom: 24, gap: 12 }}>
      {!!s().problem && !s().sheet && <Note text={s().problem} kind="error" />}
      {!!s().notice && !s().sheet && <Note text={s().notice} />}
      {route() === "home" && <Home s={s()} accent={p.accent} />}
      {route() === "settings" && <Settings s={s()} accent={p.accent} onClearCache={p.onClearCache} />}
      {vacant() && (
        <View testID="empty-state" style={{ gap: 9, paddingVertical: 13 }}>
          <Text style={{ fontSize: 19, color: paper, fontWeight: "600" }}>{empty()[0]}</Text>
          <Text style={{ fontSize: 14, color: ash, lineHeight: 22 }}>{empty()[1]}</Text>
          <Btn
            id="find-music"
            label={route() === "cloud" ? "浏览推荐歌单" : "去找歌"}
            shade={p.accent}
            strong={true}
            run={() => (route() === "cloud" ? action("nav-account", "recommend") : nav("search"))}
          />
        </View>
      )}
      {otherEntries().length > 0 && !["settings", "home"].includes(route()) && (
        <View>
          {otherEntries().map((d, i) => (
            <Row data={d} index={i} accent={p.accent} />
          ))}
        </View>
      )}
      {listEntries().length > 0 && <PlaylistGrid items={listEntries()} accent={p.accent} />}
      {records().length > 0 && !searchPage() && (
        <View>
          {records().map((t, i) => (
            <Track data={t} index={i} current={t.id === s().current} accent={p.accent} />
          ))}
        </View>
      )}
      {s().busy && !searchPage() && s().sheet !== "login" && !records().length && !listEntries().length && (
        <Note text="正在读取歌单…" />
      )}
    </View>
  );
}

function Feedback(p: { s: nativeScreen; floating?: boolean }) {
  const accent = () => tint(p.s.theme || "sun");
  const insets = safeAreaInsets();
  return (
    <View
      testID="feedback"
      accessibilityLiveRegion="polite"
      style={{
        ...row,
        gap: 8,
        borderRadius: 18,
        paddingLeft: 16,
        paddingRight: 8,
        backgroundColor: "rgba(22,28,35,0.95)",
        borderColor: colors.edgeStrong,
        borderWidth: 1,
        minHeight: 50,
        ...(p.floating
          ? { position: "absolute" as const, left: 22, right: 22, top: Math.max(44, insets().top + 10) }
          : { marginHorizontal: 16, marginBottom: 8 }),
      }}
    >
      <Text style={{ color: paper, fontSize: 13.5, flex: 1, numberOfLines: 2 }}>{p.s.feedback}</Text>
      {p.s.canUndo ? (
        <Btn id="undo" label="撤销" flat={true} shade={accent()} run={() => action("undo", "")} />
      ) : (
        <Btn id="dismiss-feedback" label="知道了" flat={true} shade={accent()} run={() => action("dismiss", "")} />
      )}
    </View>
  );
}

function PageScroll(p: { offsets: Map<string, number>; onClearCache: () => void }) {
  const s = computed(() => readScreen());
  const r = computed(() => s().route || "home");
  const col = () => tint(s().theme || "sun");
  const meta = () => sections[r()] || sections.home;
  const pullable = computed(() => ["daily", "recommend", "cloud"].includes(r()));
  const refreshing = computed(() => pullable() && !!s().busy && s().sheet !== "login");
  const records = () => s().tracks || [];
  const entries = () => s().rows || [];
  const gridPage = computed(() => r() === "recommend" || r() === "cloud");
  const listEntries = () => (gridPage() ? entries().filter((d) => d.action === "list") : []);
  const gridRows = () => {
    const items = listEntries();
    const out: (typeof items)[] = [];
    for (let i = 0; i < items.length; i += 3) out.push(items.slice(i, i + 3));
    return out;
  };
  const otherEntries = () => (gridPage() ? entries().filter((d) => d.action !== "list") : entries());
  const virtualTracks = computed(() => ["list", "likes", "daily"].includes(r()) && records().length > 0);
  const virtualGrid = computed(() => gridPage() && listEntries().length > 0);
  const key = computed(() =>
    r() === "list" ? "list:" + s().listID : r() === "result" ? "result:" + s().filter + ":" + s().query : r()
  );

  let scroller: YNode | undefined;
  let visible = "";
  effect(() => {
    const next = key();
    const y = p.offsets.get(next) || 0;
    visible = "";
    const timer = setTimeout(() => {
      if (y > 0) scroller?.scrollTo({ y, animated: false });
      visible = next;
    }, 25);
    return () => clearTimeout(timer);
  });

  const onScroll = (e: { stale?: boolean; offset: { y: number } }) => {
    if (!e.stale && visible && visible === key()) {
      if (p.offsets.size >= 48 && !p.offsets.has(visible)) p.offsets.delete(p.offsets.keys().next().value || "");
      p.offsets.set(visible, Math.max(0, e.offset.y));
    }
  };
  const onScrollEnd = (e: { offset: { y: number } }) => {
    if (visible && visible === key()) p.offsets.set(visible, Math.max(0, e.offset.y));
  };

  const listHeader = () => (
    <View style={{ paddingTop: 14, paddingBottom: 12, gap: 12 }}>
      <Text
        testID="page-title"
        role="header"
        style={{ fontFamily: inkFamily, color: colors.paperBright, fontSize: 30, letterSpacing: 0.4, numberOfLines: 2 }}
      >
        {s().playlist || meta()[0]}
      </Text>
      {!!s().problem && !s().sheet && <Note text={s().problem} kind="error" />}
      {!!s().notice && !s().sheet && <Note text={s().notice} />}
      {otherEntries().length > 0 && (
        <View>
          {otherEntries().map((d, i) => (
            <Row data={d} index={i} accent={col()} />
          ))}
        </View>
      )}
    </View>
  );

  return (
    <View style={{ flex: 1 }}>
      {virtualTracks() ? (
        pullable() ? (
          <List
            ref={(node) => {
              scroller = node;
            }}
            testID="page-scroll"
            each={records()}
            keyExtractor={(t, i) => t.id || String(i)}
            estimatedItemSize={65}
            style={{ flex: 1 }}
            contentStyle={{ paddingHorizontal: 20, paddingBottom: 24 }}
            scrollEventThrottle={32}
            onRefresh={() => action("account-reload", r())}
            refreshing={refreshing()}
            onScroll={onScroll}
            onScrollEnd={onScrollEnd}
            header={listHeader}
          >
            {(t, i) => <Track data={t()} index={i()} current={t().id === s().current} accent={col()} />}
          </List>
        ) : (
          <List
            ref={(node) => {
              scroller = node;
            }}
            testID="page-scroll"
            each={records()}
            keyExtractor={(t, i) => t.id || String(i)}
            estimatedItemSize={65}
            style={{ flex: 1 }}
            contentStyle={{ paddingHorizontal: 20, paddingBottom: 24 }}
            scrollEventThrottle={32}
            onScroll={onScroll}
            onScrollEnd={onScrollEnd}
            header={listHeader}
          >
            {(t, i) => <Track data={t()} index={i()} current={t().id === s().current} accent={col()} />}
          </List>
        )
      ) : virtualGrid() ? (
        <List
          ref={(node) => {
            scroller = node;
          }}
          testID="playlist-grid"
          each={gridRows()}
          keyExtractor={(grp, i) => grp[0]?.id || String(i)}
          estimatedItemSize={165}
          style={{ flex: 1 }}
          contentStyle={{ paddingHorizontal: 20, paddingBottom: 24 }}
          scrollEventThrottle={32}
          onRefresh={() => action("account-reload", r())}
          refreshing={refreshing()}
          onScroll={onScroll}
          onScrollEnd={onScrollEnd}
          header={listHeader}
        >
          {(grp) => (
            <View style={{ flexDirection: "row", gap: 10, alignItems: "flex-start", paddingBottom: 16 }}>
              {grp().map((d) => (
                <PlaylistCard data={d} accent={col()} />
              ))}
              {grp().length < 3 && <View style={{ flex: 1 }} />}
              {grp().length < 2 && <View style={{ flex: 1 }} />}
            </View>
          )}
        </List>
      ) : pullable() ? (
        <Scroll
          ref={(node) => {
            scroller = node;
          }}
          testID="page-scroll"
          style={{ flex: 1 }}
          scrollEventThrottle={32}
          onRefresh={() => action("account-reload", r())}
          refreshing={refreshing()}
          onScroll={onScroll}
          onScrollEnd={onScrollEnd}
        >
          <View style={{ paddingHorizontal: 20, paddingTop: 14, paddingBottom: 18, gap: 4 }}>
            <Text
              testID="page-title"
              role="header"
              style={{ fontFamily: inkFamily, color: colors.paperBright, fontSize: 30, letterSpacing: 0.4, numberOfLines: 2 }}
            >
              {s().playlist || meta()[0]}
            </Text>
          </View>
          <Body s={s()} accent={col()} onClearCache={p.onClearCache} />
        </Scroll>
      ) : (
        <Scroll
          ref={(node) => {
            scroller = node;
          }}
          testID="page-scroll"
          style={{ flex: 1 }}
          scrollEventThrottle={32}
          onScroll={onScroll}
          onScrollEnd={onScrollEnd}
        >
          {r() !== "home" && (
            <View style={{ paddingHorizontal: 20, paddingTop: 14, paddingBottom: 18, gap: 4 }}>
              <Text
                testID="page-title"
                role="header"
                style={{ fontFamily: inkFamily, color: colors.paperBright, fontSize: 30, letterSpacing: 0.4, numberOfLines: 2 }}
              >
                {s().playlist || meta()[0]}
              </Text>
            </View>
          )}
          {r() === "home" && <View style={{ height: 6 }} />}
          <Body s={s()} accent={col()} onClearCache={p.onClearCache} />
        </Scroll>
      )}
    </View>
  );
}

function SearchPane() {
  const s = computed(() => readScreen());
  return <SearchBox screen={s()} accent={tint(s().theme || "sun")} />;
}

function Shell(p: { offsets: Map<string, number>; onClearCache: () => void }) {
  const s = computed(() => readScreen());
  const r = computed(() => s().route || "home");
  const searchPage = computed(() => ["search", "result", "empty"].includes(r()));
  const insets = safeAreaInsets();
  const kb = computed(() => Math.max(0, keyboardHeight()));
  const col = () => tint(s().theme || "sun");
  const meta = () => sections[r()] || sections.home;

  return (
    <View testID={"page-" + r()} style={{ flex: 1, backgroundColor: dark, paddingBottom: kb() }}>
      <View style={{ ...row, paddingTop: Math.max(12, insets().top + 10), paddingBottom: 8, marginHorizontal: 20, gap: 8 }}>
        {r() === "home" ? (
          <Text testID="page-title" role="header" style={{ fontFamily: inkFamily, color: colors.paperBright, fontSize: 26, letterSpacing: 0.5 }}>
            {meta()[0]}
          </Text>
        ) : (
          <Text style={{ color: col(), fontFamily: "monospace", fontSize: 11, letterSpacing: 2.4 }}>{meta()[1]}</Text>
        )}
        <Text style={{ color: "#686E78", fontSize: 10.5, letterSpacing: 1.8, fontFamily: "monospace" }}>INTERLUDE</Text>
      </View>

      {searchPage() ? <SearchPane /> : <PageScroll offsets={p.offsets} onClearCache={p.onClearCache} />}

      {!!s().feedback && !s().sheet && <Feedback s={s()} />}
      {kb() <= 0 && <MiniPlayer s={s()} accent={col()} />}
      {kb() <= 0 && (
        <View
          style={{
            ...row,
            marginHorizontal: 16,
            marginBottom: Math.max(12, insets().bottom + 8),
            height: 60,
            paddingHorizontal: 6,
            borderRadius: 30,
            backgroundColor: "rgba(18,22,27,0.94)",
            borderWidth: 1,
            borderColor: "rgba(255,255,255,0.09)",
          }}
        >
          {tabs.map(([id, label]) => {
            const on = s().activeTab === id;
            return (
              <View
                testID={"tab-" + id}
                role="tab"
                accessible={true}
                focusable={true}
                accessibilityLabel={label}
                accessibilityState={{ selected: on }}
                onPress={() => tab(id)}
                style={{
                  flex: 1,
                  alignItems: "center",
                  justifyContent: "center",
                  height: 46,
                  borderRadius: 23,
                  backgroundColor: on ? colors.accentTint : "transparent",
                  gap: 3,
                }}
                pressedStyle={{ opacity: 0.72 }}
                focusVisibleStyle={{ borderWidth: 1, borderColor: col() }}
              >
                <Icon glyph={id} tint={on ? col() : "#747B84"} size={19} />
                <Text style={{ color: on ? col() : "#747B84", fontSize: 10.5, fontWeight: on ? "600" : "500" }}>{label}</Text>
              </View>
            );
          })}
        </View>
      )}
    </View>
  );
}

function App() {
  const screen = computed(() => readScreen());
  const offsets = new Map<string, number>();
  const isPlayer = computed(() => screen().route === "player");

  const sheetMounted = signal("");
  const sheetProgress = signal(0);
  let sheetTween: ReturnType<typeof Animated.tween> | null = null;
  effect(() => {
    const next = screen().sheet || "";
    sheetTween?.stop();
    if (reduceMotion()) {
      sheetMounted.set(next);
      sheetProgress.set(next ? 1 : 0);
      return;
    }
    if (next) {
      const prev = untracked(sheetMounted);
      sheetMounted.set(next);
      const from = prev && prev !== next ? 0.68 : Math.max(0.08, untracked(sheetProgress));
      sheetProgress.set(from);
      const a = Animated.tween({ from, toValue: 1, duration: prev && prev !== next ? 180 : 240, easing: "easeOut" }, sheetProgress.set);
      sheetTween = a;
      return;
    }
    if (!untracked(sheetMounted)) return;
    const a = Animated.tween({ from: untracked(sheetProgress), toValue: 0, duration: 190, easing: "easeIn" }, sheetProgress.set);
    sheetTween = a;
    a.finished.then((ok) => {
      if (ok && sheetTween === a && !(untracked(() => screen().sheet) || "")) sheetMounted.set("");
    });
  });

  const confirmKind = signal<"" | "cache">("");
  const confirmMounted = signal<"" | "cache">("");
  const confirmProgress = signal(0);
  let confirmTween: ReturnType<typeof Animated.tween> | null = null;
  effect(() => {
    const next = confirmKind();
    confirmTween?.stop();
    if (reduceMotion()) {
      confirmMounted.set(next);
      confirmProgress.set(next ? 1 : 0);
      return;
    }
    if (next) {
      confirmMounted.set(next);
      const from = Math.max(0.08, untracked(confirmProgress));
      confirmProgress.set(from);
      const a = Animated.tween({ from, toValue: 1, duration: 200, easing: "easeOut" }, confirmProgress.set);
      confirmTween = a;
      return;
    }
    if (!untracked(confirmMounted)) return;
    const a = Animated.tween({ from: untracked(confirmProgress), toValue: 0, duration: 160, easing: "easeIn" }, confirmProgress.set);
    confirmTween = a;
    a.finished.then((ok) => {
      if (ok && confirmTween === a && !untracked(confirmKind)) confirmMounted.set("");
    });
  });
  cleanup(() => {
    sheetTween?.stop();
    confirmTween?.stop();
  });

  const col = () => tint(screen().theme || "sun");
  const activeSheet = () => screen().sheet || "";

  return (
    <View style={{ flex: 1, alignItems: "center", backgroundColor: dark }}>
      <View style={{ flex: 1, width: "100%", maxWidth: 550 }}>
        {isPlayer() ? (
          <NativePlayer
            theme={screen().theme || "sun"}
            family={inkFamily}
            hasFeedback={!!screen().feedback}
            leftHand={!!screen().leftHand}
          />
        ) : (
          <Shell offsets={offsets} onClearCache={() => confirmKind.set("cache")} />
        )}
        {!!sheetMounted() && (
          <SheetOverlay
            s={screen()}
            kind={sheetMounted()}
            accent={col()}
            progress={sheetProgress()}
            open={activeSheet() === sheetMounted()}
          />
        )}
        {(isPlayer() || !!activeSheet()) && !!screen().feedback && <Feedback s={screen()} floating={true} />}
        {confirmMounted() === "cache" && (
          <ConfirmDialog
            idPrefix="cache"
            title="清空音频缓存"
            body={
              "确定要清空已缓存的 " +
              (screen().cacheCount || 0) +
              " 首音频（共 " +
              (screen().cacheSize || "0 B") +
              "）吗？清空后再次播放需要重新联网加载。"
            }
            confirmLabel="确认清空"
            progress={confirmProgress()}
            open={confirmKind() === "cache"}
            onCancel={() => confirmKind.set("")}
            onConfirm={() => {
              confirmKind.set("");
              action("clear-cache", "");
            }}
          />
        )}
      </View>
    </View>
  );
}

mount(App);
