import { List, Scroll, Text, View, cleanup, computed, createAnimatedValue, effect, mount, reduceMotion, safeAreaInsets, signal, untracked } from "nsgo";
import { Input } from "nsgo/base";
import type { AnimatedValue, CompositeAnimation, GestureResponderEvent, YNode } from "nsgo";
import { action, back, keyboardHeight, nav, readScreen, tab } from "interlude/full";
import type { nativeScreen, nativeTrack } from "interlude/full";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import { NativePlayer } from "./NativePlayer";
import { Btn, Caption, Home, Note, PlaylistCard, PlaylistGrid, Row, Track } from "./LibraryUI";
import { SearchBox } from "./SearchBox";
import { MiniPlayer } from "./components/MiniPlayer";
import { ConfirmDialog, SheetOverlay } from "./components/Sheets";
import { EFFECTS, SPRINGS, springTo, timingTo } from "./motion";
import { ash, colors, dark, fill, paper, row, tint } from "./tokens";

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

function Settings(p: { s: nativeScreen; accent: string; onClearCache: () => void; onRecoverPrefs: () => void }) {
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
                : d.id === "prefs-recover"
                  ? () => p.onRecoverPrefs()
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

function Body(p: { s: nativeScreen; accent: string; onClearCache: () => void; onRecoverPrefs: () => void }) {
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
  const canRetryEmptyPage = () =>
    !!s().problem && !s().sheet && !s().busy && !records().length && !listEntries().length && ["recommend", "cloud", "daily", "list"].includes(route());

  return (
    <View style={{ paddingHorizontal: 20, paddingBottom: 24, gap: 12 }}>
      {canRetryEmptyPage() && (
        <View style={{ gap: 10, paddingVertical: 10 }}>
          <Text style={{ fontSize: 15, color: ash, lineHeight: 22 }}>{s().problem}</Text>
          <Btn
            id="retry-page"
            label="重新加载"
            strong={true}
            shade={p.accent}
            run={() => action(route() === "list" ? "list-reload" : "account-reload", route())}
          />
        </View>
      )}
      {route() === "home" && <Home s={s()} accent={p.accent} />}
      {route() === "settings" && <Settings s={s()} accent={p.accent} onClearCache={p.onClearCache} onRecoverPrefs={p.onRecoverPrefs} />}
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
      {route() === "list" && records().length > 0 && (s().hasMore || s().loadMoreBusy || !!s().loadMoreErr) && (
        <ListPaginationFooter s={s()} count={records().length} accent={p.accent} />
      )}
      {s().busy && !searchPage() && s().sheet !== "login" && !records().length && !listEntries().length && (
        <Note text="正在读取歌单…" />
      )}
    </View>
  );
}

type TrackListItem =
  | { kind: "track"; track: nativeTrack; index: number }
  | { kind: "pagination" }
  | { kind: "empty-filter" };

function ListPaginationFooter(p: { s: nativeScreen; count: number; accent: string; onRetry?: () => void }) {
  const loaded = () => p.s.loadedCount || p.count;
  const total = () => p.s.totalCount || p.count;
  const trigger = () => {
    if (p.s.loadMoreBusy) return;
    p.onRetry?.();
    action("list-more", p.s.listID || "");
  };
  return (
    <View testID="list-pagination" style={{ alignItems: "center", justifyContent: "center", paddingVertical: 18, gap: 6 }}>
      {p.s.loadMoreBusy ? (
        <Text style={{ fontSize: 12.5, color: ash }}>{`正在加载更多曲目（${loaded()} / ${total()}）…`}</Text>
      ) : p.s.loadMoreErr ? (
        <View style={{ alignItems: "center", gap: 6 }}>
          <Text role="alert" style={{ fontSize: 12.5, color: "#F2B8AD" }}>
            {p.s.loadMoreErr}
          </Text>
          <Btn id="list-load-more" label="重试加载" flat={true} shade={p.accent} run={trigger} />
        </View>
      ) : (
        <View role="button" accessible={true} focusable={true} onPress={trigger} pressedStyle={{ opacity: 0.72 }} style={{ paddingVertical: 6, paddingHorizontal: 12 }}>
          <Text style={{ fontSize: 12.5, color: ash }}>{`继续下滑加载更多（${loaded()} / ${total()}）`}</Text>
        </View>
      )}
    </View>
  );
}

function FloatingToast(p: { s: nativeScreen; isPlayer?: boolean }) {
  const accent = () => tint(p.s.theme || "sun");
  const insets = safeAreaInsets();
  const enter = createAnimatedValue(reduceMotion() ? 1 : 0);
  const enterRun = springTo(enter, 1, SPRINGS.card);
  cleanup(() => enterRun?.stop());
  const slideY = enter.interpolate({ inputRange: [0, 1], outputRange: [-14, 0], extrapolate: "clamp" });
  const scale = enter.interpolate({ inputRange: [0, 1], outputRange: [0.96, 1], extrapolate: "clamp" });

  const hasFeedback = () => !!p.s.feedback;
  const hasProblem = () => !hasFeedback() && !p.isPlayer && !p.s.sheet && !!p.s.problem;
  const hasNotice = () => !hasFeedback() && !hasProblem() && !p.s.sheet && !!p.s.notice;
  const isError = () => hasProblem();
  const text = () => (hasFeedback() ? p.s.feedback : hasProblem() ? p.s.problem : p.s.notice);
  const route = () => p.s.route || "home";
  const canRetry = () => hasProblem() && !p.s.busy && ["recommend", "cloud", "daily", "list"].includes(route());

  return (
    <View
      testID="feedback"
      accessibilityLiveRegion="polite"
      style={{
        ...row,
        position: "absolute",
        left: 20,
        right: 20,
        top: Math.max(44, insets().top + 10),
        gap: 8,
        borderRadius: 18,
        paddingLeft: 16,
        paddingRight: hasNotice() ? 16 : 8,
        paddingVertical: 10,
        backgroundColor: isError() ? "rgba(44,24,22,0.96)" : "rgba(22,28,35,0.96)",
        borderColor: isError() ? "#63352F" : colors.edgeStrong,
        borderWidth: 1,
        minHeight: 46,
        opacity: enter,
        transform: [{ translateY: slideY }, { scale }],
      }}
    >
      <Text
        role={isError() ? "alert" : undefined}
        style={{ color: isError() ? "#F6DDD6" : paper, fontSize: 13.5, lineHeight: 19, flex: 1, numberOfLines: 2 }}
      >
        {text()}
      </Text>
      {hasFeedback() ? (
        p.s.canUndo ? (
          <Btn id="undo" label="撤销" flat={true} shade={accent()} run={() => action("undo", "")} />
        ) : (
          <Btn id="dismiss-feedback" label="知道了" flat={true} shade={accent()} run={() => action("dismiss", "")} />
        )
      ) : canRetry() ? (
        <Btn
          id="retry-toast"
          label="重试"
          flat={true}
          shade="#F2B8AD"
          run={() => action(route() === "list" ? "list-reload" : "account-reload", route())}
        />
      ) : hasProblem() ? (
        <Btn id="dismiss-feedback" label="知道了" flat={true} shade="#F2B8AD" run={() => action("dismiss", "")} />
      ) : null}
    </View>
  );
}

function PageScroll(p: { s: () => nativeScreen; offsets: Map<string, number>; onClearCache: () => void; onRecoverPrefs: () => void }) {
  const s = p.s;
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
  const listFilter = signal("");
  const filterQuery = () => (r() === "list" ? listFilter().trim().toLowerCase() : "");
  const filteredRecords = () => {
    const all = records();
    const q = filterQuery();
    if (!q) return all.map((track, index) => ({ track, index }));
    return all
      .map((track, index) => ({ track, index }))
      .filter(({ track }) => (track.title || "").toLowerCase().includes(q) || (track.artist || "").toLowerCase().includes(q) || (track.note || "").toLowerCase().includes(q));
  };
  const currentTrackIdx = () => {
    const cur = s().current;
    if (!cur) return -1;
    return filteredRecords().findIndex((x) => x.track.id === cur);
  };
  const showListFooter = () =>
    r() === "list" && !filterQuery() && records().length > 0 && (s().hasMore || s().loadMoreBusy || !!s().loadMoreErr);
  const trackItems = (): TrackListItem[] => {
    const matched = filteredRecords();
    const items: TrackListItem[] = matched.map(({ track, index }) => ({ kind: "track", track, index }));
    if (filterQuery() && items.length === 0) items.push({ kind: "empty-filter" });
    if (showListFooter()) items.push({ kind: "pagination" });
    return items;
  };
  const key = computed(() =>
    r() === "list" ? "list:" + s().listID : r() === "result" ? "result:" + s().filter + ":" + s().query : r()
  );

  let scroller: YNode | undefined;
  let filterInput: YNode | undefined;
  let visible = "";
  let lastAutoLoadKey = "";
  effect(() => {
    const next = key();
    const y = p.offsets.get(next) || 0;
    visible = "";
    lastAutoLoadKey = "";
    listFilter.set("");
    const timer = setTimeout(() => {
      if (y > 0) scroller?.scrollTo({ y, animated: false });
      visible = next;
    }, 25);
    return () => clearTimeout(timer);
  });

  const jumpToCurrent = () => {
    const idx = currentTrackIdx();
    if (idx < 0) return;
    scroller?.scrollTo({ y: Math.max(0, idx * 65 - 120), animated: true });
  };

  const maybeLoadMore = (scrollY: number) => {
    if (r() !== "list" || filterQuery()) return;
    const cur = s();
    if (!cur.hasMore || cur.loadMoreBusy || !!cur.loadMoreErr) return;
    const count = records().length;
    if (count === 0) return;
    const triggerY = Math.max(0, count * 65 - 1400);
    if (scrollY < triggerY) return;
    const loadKey = `${cur.listID || ""}:${count}`;
    if (lastAutoLoadKey === loadKey) return;
    lastAutoLoadKey = loadKey;
    action("list-more", cur.listID || "");
  };

  const onScroll = (e: { stale?: boolean; offset: { y: number } }) => {
    if (!e.stale && visible && visible === key()) {
      const y = Math.max(0, e.offset.y);
      if (p.offsets.size >= 48 && !p.offsets.has(visible)) p.offsets.delete(p.offsets.keys().next().value || "");
      p.offsets.set(visible, y);
      maybeLoadMore(y);
    }
  };
  const onScrollEnd = (e: { offset: { y: number } }) => {
    if (visible && visible === key()) {
      const y = Math.max(0, e.offset.y);
      p.offsets.set(visible, y);
      maybeLoadMore(y);
    }
  };

  const listHeader = () => (
    <View style={{ paddingTop: 14, paddingBottom: 12, gap: 10 }}>
      <View style={{ gap: 4 }}>
        <Text
          testID="page-title"
          role="header"
          style={{ color: colors.paperBright, fontSize: 30, fontWeight: "600", letterSpacing: 0.4, numberOfLines: 2 }}
        >
          {s().playlist || meta()[0]}
        </Text>
        {r() === "list" && s().totalCount > 0 && (
          <View style={{ ...row, justifyContent: "space-between", gap: 8 }}>
            <Text testID="playlist-count" style={{ fontSize: 12.5, color: ash }}>
              {filterQuery()
                ? `匹配 ${filteredRecords().length} / ${records().length} 首`
                : `共 ${s().totalCount} 首`}
            </Text>
            {currentTrackIdx() >= 0 && (
              <Btn id="locate-current" label="定位当前" flat={true} shade={col()} run={jumpToCurrent} />
            )}
          </View>
        )}
      </View>
      {r() === "list" && records().length >= 15 && (
        <View
          style={{
            ...row,
            paddingLeft: 12,
            paddingRight: 4,
            backgroundColor: "#161B21",
            minHeight: 42,
            borderWidth: 1,
            borderColor: "rgba(255,255,255,0.09)",
            borderRadius: 14,
          }}
        >
          <Icon glyph="search" size={16} tint={ash} />
          <Input
            testID="playlist-filter"
            ref={(node) => {
              filterInput = node;
            }}
            value={listFilter()}
            placeholder="筛选歌单内曲目或歌手"
            accessibilityLabel="筛选歌单内曲目或歌手"
            onChange={({ value }) => listFilter.set(value)}
            onSubmit={() => filterInput?.blur()}
            maxLength={60}
            autoCorrect={false}
            autoCapitalize="none"
            returnKeyType="search"
            style={{ color: paper, backgroundColor: "#161B21", paddingHorizontal: 8, flex: 1, minHeight: 38, fontSize: 14 }}
          />
          {!!listFilter() && (
            <View
              testID="clear-playlist-filter"
              role="button"
              accessible={true}
              focusable={true}
              accessibilityLabel="清空筛选"
              onPress={() => {
                listFilter.set("");
                filterInput?.blur();
              }}
              style={{ width: 36, height: 36, alignItems: "center", justifyContent: "center" }}
            >
              <Icon glyph="close" size={15} tint={ash} />
            </View>
          )}
        </View>
      )}
      {otherEntries().length > 0 && (
        <View>
          {otherEntries().map((d, i) => (
            <Row data={d} index={i} accent={col()} />
          ))}
        </View>
      )}
    </View>
  );

  const renderTrackItem = (item: () => TrackListItem) => {
    const cur = item();
    if (cur.kind === "pagination") {
      return (
        <ListPaginationFooter
          s={s()}
          count={records().length}
          accent={col()}
          onRetry={() => {
            lastAutoLoadKey = "";
          }}
        />
      );
    }
    if (cur.kind === "empty-filter") {
      return (
        <View testID="playlist-filter-empty" style={{ alignItems: "center", paddingVertical: 28 }}>
          <Text style={{ fontSize: 13.5, color: ash }}>没有找到匹配的曲目</Text>
        </View>
      );
    }
    return <Track data={cur.track} index={cur.index} current={cur.track.id === s().current} accent={col()} />;
  };

  return (
    <View style={{ flex: 1 }}>
      {virtualTracks() ? (
        pullable() ? (
          <List
            ref={(node) => {
              scroller = node;
            }}
            testID="page-scroll"
            each={trackItems()}
            keyExtractor={(item) =>
              item.kind === "pagination"
                ? "__list-pagination__"
                : item.kind === "empty-filter"
                  ? "__list-empty-filter__"
                  : item.track.id || String(item.index)
            }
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
            {renderTrackItem}
          </List>
        ) : (
          <List
            ref={(node) => {
              scroller = node;
            }}
            testID="page-scroll"
            each={trackItems()}
            keyExtractor={(item) =>
              item.kind === "pagination"
                ? "__list-pagination__"
                : item.kind === "empty-filter"
                  ? "__list-empty-filter__"
                  : item.track.id || String(item.index)
            }
            estimatedItemSize={65}
            style={{ flex: 1 }}
            contentStyle={{ paddingHorizontal: 20, paddingBottom: 24 }}
            scrollEventThrottle={32}
            onScroll={onScroll}
            onScrollEnd={onScrollEnd}
            header={listHeader}
          >
            {renderTrackItem}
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
              style={{ color: colors.paperBright, fontSize: 30, fontWeight: "600", letterSpacing: 0.4, numberOfLines: 2 }}
            >
              {s().playlist || meta()[0]}
            </Text>
          </View>
          <Body s={s()} accent={col()} onClearCache={p.onClearCache} onRecoverPrefs={p.onRecoverPrefs} />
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
                style={{ color: colors.paperBright, fontSize: 30, fontWeight: "600", letterSpacing: 0.4, numberOfLines: 2 }}
              >
                {s().playlist || meta()[0]}
              </Text>
            </View>
          )}
          {r() === "home" && <View style={{ height: 6 }} />}
          <Body s={s()} accent={col()} onClearCache={p.onClearCache} onRecoverPrefs={p.onRecoverPrefs} />
        </Scroll>
      )}
    </View>
  );
}

function SearchPane(p: { s: () => nativeScreen }) {
  return <SearchBox screen={p.s()} accent={tint(p.s().theme || "sun")} />;
}

function routeDepth(route: string): number {
  if (route === "list") return 2;
  if (route === "likes" || route === "daily" || route === "recommend" || route === "cloud") return 1;
  return 0;
}

function Shell(p: {
  screen: () => ReturnType<typeof readScreen>;
  offsets: Map<string, number>;
  onClearCache: () => void;
  onRecoverPrefs: () => void;
  playerAnim: AnimatedValue;
  isPlayer: () => boolean;
  onPlayerDragStart: () => void;
  onPlayerDragMove: (progress: number) => void;
  onPlayerDragEnd: (open: boolean) => void;
}) {
  const s = p.screen;
  const r = computed(() => s().route || "home");
  const searchPage = computed(() => ["search", "result", "empty"].includes(r()));
  const pageKey = computed(() => {
    const rt = r();
    if (rt === "list") return "list:" + (s().listID || "");
    if (rt === "result" || rt === "empty") return "search";
    return rt;
  });
  const insets = safeAreaInsets();
  const kb = computed(() => Math.max(0, keyboardHeight()));
  const col = () => tint(s().theme || "sun");
  const meta = () => sections[r()] || sections.home;
  const shellW = signal(390);
  const dockW = signal(0);
  const activeIdx = computed(() => Math.max(0, tabs.findIndex(([id]) => id === (s().activeTab || "home"))));
  const pillX = createAnimatedValue(0);
  let pillAnim: CompositeAnimation | null = null;
  let pillInit = false;
  let dockScrubbing = false;
  let dockScrub: { id: number; sx: number; originX: number; moved: boolean } | null = null;

  effect(() => {
    const w = dockW();
    const idx = activeIdx();
    if (w <= 12 || dockScrubbing) return;
    const slotW = (w - 12) / tabs.length;
    const target = idx * slotW;
    pillAnim?.stop();
    if (!pillInit || reduceMotion()) {
      pillX.set(target);
      pillInit = true;
      return;
    }
    pillAnim = springTo(pillX, target, SPRINGS.spatialPill);
  });

  // Spatial recession when the full-screen player rises above Shell
  const shellY = p.playerAnim.interpolate({ inputRange: [0, 1], outputRange: [0, 8], extrapolate: "clamp" });
  const shellScale = p.playerAnim.interpolate({ inputRange: [0, 1], outputRange: [1, 0.945], extrapolate: "clamp" });
  const shellDimOp = p.playerAnim.interpolate({ inputRange: [0, 1], outputRange: [0, 0.44], extrapolate: "clamp" });

  // Dual-track page transitions (Spatial spring + zero-overshoot Effects fade)
  const pageX = createAnimatedValue(0);
  const pageScale = createAnimatedValue(1);
  const pageOp = createAnimatedValue(1);
  let pageRunX: CompositeAnimation | null = null;
  let pageRunScale: CompositeAnimation | null = null;
  let pageRunOp: CompositeAnimation | null = null;
  let prevPageKey = untracked(pageKey);
  let prevDepth = routeDepth(untracked(r));
  let prevTabIdx = untracked(activeIdx);
  effect(() => {
    const nextKey = pageKey();
    const nextDepth = routeDepth(untracked(r));
    const nextTabIdx = untracked(activeIdx);
    if (nextKey === prevPageKey) return;
    const dDepth = nextDepth - prevDepth;
    const dTab = nextTabIdx - prevTabIdx;
    prevPageKey = nextKey;
    prevDepth = nextDepth;
    prevTabIdx = nextTabIdx;

    pageRunX?.stop();
    pageRunScale?.stop();
    pageRunOp?.stop();
    if (reduceMotion()) {
      pageX.set(0);
      pageScale.set(1);
      pageOp.set(1);
      return;
    }
    let startX = 28;
    let startScale = 0.992;
    if (dDepth > 0) {
      startX = 48;
      startScale = 0.985;
    } else if (dDepth < 0) {
      startX = -36;
      startScale = 0.99;
    } else if (dTab !== 0) {
      startX = dTab > 0 ? 30 : -30;
      startScale = 0.994;
    }
    pageX.set(startX);
    pageScale.set(startScale);
    pageOp.set(0.38);
    pageRunX = springTo(pageX, 0, SPRINGS.spatialPage);
    pageRunScale = springTo(pageScale, 1, SPRINGS.spatialPage);
    pageRunOp = timingTo(pageOp, 1, EFFECTS.default);
  });

  // Edge-swipe back gesture rail (left edge, plus right edge in left-hand mirror mode)
  let edgeDrag: { id: number; sx: number; at: number; dir: 1 | -1 } | null = null;
  function onEdgeGrant(e: GestureResponderEvent, dir: 1 | -1) {
    edgeDrag = { id: e.identifier, sx: e.pageX, at: performance.now(), dir };
    pageRunX?.stop();
    pageRunScale?.stop();
  }
  function onEdgeMove(e: GestureResponderEvent) {
    const g = edgeDrag;
    if (!g || g.id !== e.identifier) return;
    const d = Math.max(0, (e.pageX - g.sx) * g.dir);
    const w = Math.max(240, untracked(shellW));
    const progress = Math.min(1, d / w);
    pageX.set(d * g.dir * 0.85);
    pageScale.set(1 - 0.018 * progress);
  }
  function onEdgeEnd(e: GestureResponderEvent, cancelled = false) {
    const g = edgeDrag;
    if (!g || g.id !== e.identifier) return;
    edgeDrag = null;
    const d = Math.max(0, (e.pageX - g.sx) * g.dir);
    const dt = Math.max(1, performance.now() - g.at);
    const w = Math.max(240, untracked(shellW));
    if (!cancelled && (d > w * 0.28 || (d > 48 && dt < 260))) {
      back();
      return;
    }
    pageRunX?.stop();
    pageRunScale?.stop();
    pageRunX = springTo(pageX, 0, SPRINGS.spatialPage);
    pageRunScale = springTo(pageScale, 1, SPRINGS.spatialPage);
  }

  // Magnetic scrub gesture on the 3-tab Dock
  function onDockGrant(e: GestureResponderEvent) {
    const w = untracked(dockW);
    if (w <= 12) return;
    const slotW = (w - 12) / tabs.length;
    dockScrub = { id: e.identifier, sx: e.pageX, originX: untracked(activeIdx) * slotW, moved: false };
  }
  function onDockMove(e: GestureResponderEvent) {
    const g = dockScrub;
    const w = untracked(dockW);
    if (!g || g.id !== e.identifier || w <= 12) return;
    const dx = e.pageX - g.sx;
    if (!g.moved && Math.abs(dx) > 10) {
      g.moved = true;
      dockScrubbing = true;
      pillAnim?.stop();
    }
    if (!g.moved) return;
    const slotW = (w - 12) / tabs.length;
    const maxX = slotW * (tabs.length - 1);
    const nextX = Math.max(0, Math.min(maxX, g.originX + dx));
    pillX.set(nextX);
    const nearest = Math.max(0, Math.min(tabs.length - 1, Math.round(nextX / slotW)));
    const nextId = tabs[nearest]?.[0];
    if (nextId && nextId !== untracked(s).activeTab) {
      tab(nextId);
    }
  }
  function onDockEnd(e: GestureResponderEvent, fallbackTab?: string, cancelled = false) {
    const g = dockScrub;
    if (!g || g.id !== e.identifier) return;
    const wasMoved = g.moved;
    dockScrub = null;
    dockScrubbing = false;
    if (wasMoved) {
      const w = untracked(dockW);
      if (w > 12) {
        const slotW = (w - 12) / tabs.length;
        pillAnim?.stop();
        pillAnim = springTo(pillX, untracked(activeIdx) * slotW, SPRINGS.spatialPill);
      }
      return;
    }
    if (!cancelled && fallbackTab) tab(fallbackTab);
  }

  cleanup(() => {
    pillAnim?.stop();
    pageRunX?.stop();
    pageRunScale?.stop();
    pageRunOp?.stop();
  });

  return (
    <View
      testID={p.isPlayer() ? undefined : "page-" + r()}
      onLayout={({ bounds }) => {
        if (Math.abs(bounds.size.width - untracked(shellW)) > 0.5) shellW.set(bounds.size.width);
      }}
      style={{
        flex: 1,
        backgroundColor: dark,
        paddingBottom: kb(),
        pointerEvents: p.isPlayer() ? "none" : "auto",
        transform: [{ translateY: shellY }, { scale: shellScale }],
      }}
    >
      {/* Anchored top header — stays rock-steady during page transitions */}
      <View style={{ ...row, paddingTop: Math.max(12, insets().top + 10), paddingBottom: 8, marginHorizontal: 20, gap: 8 }}>
        {r() === "home" ? (
          <Text testID="page-title" role="header" style={{ color: colors.paperBright, fontSize: 26, fontWeight: "600", letterSpacing: 0.5 }}>
            {meta()[0]}
          </Text>
        ) : (
          <Text style={{ color: col(), fontFamily: "monospace", fontSize: 11, letterSpacing: 2.4 }}>{meta()[1]}</Text>
        )}
        <Text style={{ color: "#686E78", fontSize: 10.5, letterSpacing: 1.8, fontFamily: "monospace" }}>INTERLUDE</Text>
      </View>

      <View style={{ flex: 1 }}>
        <View style={{ flex: 1, opacity: pageOp, transform: [{ translateX: pageX }, { scale: pageScale }] }}>
          {searchPage() ? <SearchPane s={s} /> : <PageScroll s={s} offsets={p.offsets} onClearCache={p.onClearCache} onRecoverPrefs={p.onRecoverPrefs} />}
        </View>
        {s().canBack && !p.isPlayer() && !reduceMotion() && (
          <View
            onStartShouldSetResponder={() => true}
            onResponderGrant={(e) => onEdgeGrant(e, 1)}
            onResponderMove={onEdgeMove}
            onResponderRelease={(e) => onEdgeEnd(e, false)}
            onResponderTerminate={(e) => onEdgeEnd(e, true)}
            style={{ position: "absolute", left: 0, top: 0, bottom: 0, width: 22 }}
          />
        )}
        {s().canBack && !!s().leftHand && !p.isPlayer() && !reduceMotion() && (
          <View
            onStartShouldSetResponder={() => true}
            onResponderGrant={(e) => onEdgeGrant(e, -1)}
            onResponderMove={onEdgeMove}
            onResponderRelease={(e) => onEdgeEnd(e, false)}
            onResponderTerminate={(e) => onEdgeEnd(e, true)}
            style={{ position: "absolute", right: 0, top: 0, bottom: 0, width: 22 }}
          />
        )}
      </View>

      {kb() <= 0 && (
        <MiniPlayer
          s={s()}
          accent={col()}
          onPlayerDragStart={p.onPlayerDragStart}
          onPlayerDragMove={p.onPlayerDragMove}
          onPlayerDragEnd={p.onPlayerDragEnd}
        />
      )}
      {kb() <= 0 && (
        <View
          onLayout={({ bounds }) => {
            if (Math.abs(bounds.size.width - untracked(dockW)) > 0.5) dockW.set(bounds.size.width);
          }}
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
          {dockW() > 12 && (
            <View
              style={{
                position: "absolute",
                left: 6,
                top: 6,
                width: (dockW() - 12) / tabs.length,
                height: 46,
                borderRadius: 23,
                backgroundColor: colors.accentTint,
                pointerEvents: "none",
                transform: [{ translateX: pillX }],
              }}
            />
          )}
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
                onStartShouldSetResponder={() => true}
                onResponderGrant={onDockGrant}
                onResponderMove={onDockMove}
                onResponderRelease={(e) => onDockEnd(e, id, false)}
                onResponderTerminate={(e) => onDockEnd(e, id, true)}
                style={{
                  flex: 1,
                  alignItems: "center",
                  justifyContent: "center",
                  height: 46,
                  borderRadius: 23,
                  backgroundColor: on && dockW() <= 12 ? colors.accentTint : "transparent",
                  gap: 3,
                }}
                pressedStyle={{ opacity: 0.72, transform: [{ scale: 0.94 }] }}
                focusVisibleStyle={{ borderWidth: 1, borderColor: col() }}
              >
                <Icon glyph={id} tint={on ? col() : "#747B84"} size={19} />
                <Text style={{ color: on ? col() : "#747B84", fontSize: 10.5, fontWeight: on ? "600" : "500" }}>{label}</Text>
              </View>
            );
          })}
        </View>
      )}
      <View style={{ ...fill, backgroundColor: "#000000", opacity: shellDimOp, pointerEvents: "none" }} />
    </View>
  );
}

function App() {
  const screen = computed(() => readScreen());
  let lastShellScreen = untracked(screen);
  const shellScreen = computed(() => {
    const cur = screen();
    if (cur.route !== "player") lastShellScreen = cur;
    return cur.route === "player" ? lastShellScreen : cur;
  });
  const offsets = new Map<string, number>();
  const isPlayer = computed(() => {
    const cur = screen();
    if (cur.route !== "player") lastShellScreen = cur;
    return cur.route === "player";
  });
  const shellMounted = signal(!untracked(isPlayer));
  const playerMounted = signal(untracked(isPlayer));
  const playerAnim = createAnimatedValue(untracked(isPlayer) ? 1 : 0);
  const playerY = playerAnim.interpolate({ inputRange: [0, 1], outputRange: [860, 0], extrapolate: "clamp" });
  const playerOp = playerAnim.interpolate({ inputRange: [0, 0.04, 1], outputRange: [0, 1, 1], extrapolate: "clamp" });
  let playerRun: CompositeAnimation | null = null;
  let playerSeq = 0;
  let playerDragging = false;

  effect(() => {
    const open = isPlayer();
    if (playerDragging) return;
    const seq = ++playerSeq;
    playerRun?.stop();
    playerRun = null;
    if (reduceMotion()) {
      playerMounted.set(open);
      shellMounted.set(!open);
      playerAnim.set(open ? 1 : 0);
      return;
    }
    if (open) {
      playerMounted.set(true);
      playerRun = springTo(playerAnim, 1, SPRINGS.spatialSheet, (ok) => {
        if (ok && playerSeq === seq && untracked(isPlayer) && !playerDragging) shellMounted.set(false);
      });
      return;
    }
    shellMounted.set(true);
    if (!untracked(playerMounted)) return;
    playerRun = springTo(playerAnim, 0, SPRINGS.spatialSheet, (ok) => {
      if (ok && playerSeq === seq && !untracked(isPlayer)) playerMounted.set(false);
    });
  });

  const onPlayerDragStart = () => {
    playerDragging = true;
    playerRun?.stop();
    playerRun = null;
    if (!untracked(shellMounted)) shellMounted.set(true);
    if (!untracked(playerMounted)) playerMounted.set(true);
  };
  const onPlayerDragMove = (progress: number) => {
    playerAnim.set(Math.max(0, Math.min(1, progress)));
  };
  const onMiniDragEnd = (shouldOpen: boolean) => {
    playerDragging = false;
    if (shouldOpen) {
      nav("player");
      const seq = ++playerSeq;
      playerRun?.stop();
      playerRun = springTo(playerAnim, 1, SPRINGS.spatialSheet, (ok) => {
        if (ok && playerSeq === seq && untracked(isPlayer) && !playerDragging) shellMounted.set(false);
      });
      return;
    }
    const seq = ++playerSeq;
    playerRun?.stop();
    playerRun = springTo(playerAnim, 0, SPRINGS.spatialSheet, (ok) => {
      if (ok && playerSeq === seq && !untracked(isPlayer)) playerMounted.set(false);
    });
  };
  const onPlayerDismissEnd = (shouldDismiss: boolean) => {
    playerDragging = false;
    if (shouldDismiss) {
      back();
      const seq = ++playerSeq;
      playerRun?.stop();
      playerRun = springTo(playerAnim, 0, SPRINGS.spatialSheet, (ok) => {
        if (ok && playerSeq === seq && !untracked(isPlayer)) playerMounted.set(false);
      });
      return;
    }
    const seq = ++playerSeq;
    playerRun?.stop();
    playerRun = springTo(playerAnim, 1, SPRINGS.spatialSheet, (ok) => {
      if (ok && playerSeq === seq && untracked(isPlayer) && !playerDragging) shellMounted.set(false);
    });
  };

  const sheetMounted = signal("");
  const sheetAnim = createAnimatedValue(0);
  let sheetRun: CompositeAnimation | null = null;
  let sheetSeq = 0;
  effect(() => {
    const next = screen().sheet || "";
    const seq = ++sheetSeq;
    sheetRun?.stop();
    sheetRun = null;
    if (reduceMotion()) {
      sheetMounted.set(next);
      sheetAnim.set(next ? 1 : 0);
      return;
    }
    if (next) {
      const prev = untracked(sheetMounted);
      sheetMounted.set(next);
      if (prev && prev !== next) sheetAnim.set(0.72);
      sheetRun = springTo(sheetAnim, 1, SPRINGS.spatialSheet);
      return;
    }
    if (!untracked(sheetMounted)) return;
    sheetRun = timingTo(sheetAnim, 0, EFFECTS.default, (ok) => {
      if (ok && sheetSeq === seq && !(untracked(() => screen().sheet) || "")) sheetMounted.set("");
    });
  });

  const confirmKind = signal<"" | "cache" | "prefs-recover">("");
  const confirmMounted = signal<"" | "cache" | "prefs-recover">("");
  const confirmAnim = createAnimatedValue(0);
  let confirmRun: CompositeAnimation | null = null;
  let confirmSeq = 0;
  effect(() => {
    const next = confirmKind();
    const seq = ++confirmSeq;
    confirmRun?.stop();
    confirmRun = null;
    if (reduceMotion()) {
      confirmMounted.set(next);
      confirmAnim.set(next ? 1 : 0);
      return;
    }
    if (next) {
      confirmMounted.set(next);
      confirmRun = springTo(confirmAnim, 1, SPRINGS.card);
      return;
    }
    if (!untracked(confirmMounted)) return;
    confirmRun = timingTo(confirmAnim, 0, EFFECTS.fast, (ok) => {
      if (ok && confirmSeq === seq && !untracked(confirmKind)) confirmMounted.set("");
    });
  });
  cleanup(() => {
    playerRun?.stop();
    sheetRun?.stop();
    confirmRun?.stop();
  });

  const col = () => tint(screen().theme || "sun");
  const activeSheet = () => screen().sheet || "";

  return (
    <View style={{ flex: 1, alignItems: "center", backgroundColor: dark }}>
      <View style={{ flex: 1, width: "100%", maxWidth: 550, overflow: "hidden" }}>
        {shellMounted() && (
          <Shell
            screen={shellScreen}
            offsets={offsets}
            onClearCache={() => confirmKind.set("cache")}
            onRecoverPrefs={() => confirmKind.set("prefs-recover")}
            playerAnim={playerAnim}
            isPlayer={isPlayer}
            onPlayerDragStart={onPlayerDragStart}
            onPlayerDragMove={onPlayerDragMove}
            onPlayerDragEnd={onMiniDragEnd}
          />
        )}
        {playerMounted() && (
          <View
            style={{
              ...fill,
              opacity: playerOp,
              pointerEvents: isPlayer() ? "auto" : "none",
              transform: [{ translateY: playerY }],
            }}
          >
            <NativePlayer
              theme={screen().theme || "sun"}
              hasFeedback={!!screen().feedback}
              leftHand={!!screen().leftHand}
              open={isPlayer()}
              onDragStart={onPlayerDragStart}
              onDragMove={onPlayerDragMove}
              onDragEnd={onPlayerDismissEnd}
            />
          </View>
        )}
        {!!sheetMounted() && (
          <SheetOverlay
            s={screen()}
            kind={sheetMounted()}
            accent={col()}
            anim={sheetAnim}
            open={activeSheet() === sheetMounted()}
          />
        )}
        {(!!screen().feedback || (!activeSheet() && (!!screen().notice || (!isPlayer() && !!screen().problem)))) && (
          <FloatingToast s={screen()} isPlayer={isPlayer()} />
        )}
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
            anim={confirmAnim}
            open={confirmKind() === "cache"}
            onCancel={() => confirmKind.set("")}
            onConfirm={() => {
              confirmKind.set("");
              action("clear-cache", "");
            }}
          />
        )}
        {confirmMounted() === "prefs-recover" && (
          <ConfirmDialog
            idPrefix="prefs-recover"
            title="恢复本地配置"
            body="原配置文件异常，将先备份为 .bak 文件并重建可写配置，之后即可正常保存收藏与偏好设置。"
            confirmLabel="备份并恢复"
            anim={confirmAnim}
            open={confirmKind() === "prefs-recover"}
            onCancel={() => confirmKind.set("")}
            onConfirm={() => {
              confirmKind.set("");
              action("prefs-recover", "");
            }}
          />
        )}
      </View>
    </View>
  );
}

mount(App);
