import { Canvas, List, Scroll, Text, View, cleanup, safeAreaInsets, untracked } from "nsgo";
import type { AnimatedValue, CompositeAnimation, GestureResponderEvent } from "nsgo";
import { action } from "interlude/full";
import type { nativeScreen } from "interlude/full";
import { Btn, Note, Row, Track } from "../LibraryUI";
import { SPRINGS, springTo } from "../motion";
import { ash, colors, edge, paper, sheetChrome } from "../tokens";

function QRBlock(p: { value: string }) {
  return (
    <View style={{ width: 176, height: 176, backgroundColor: paper, borderRadius: 8, alignSelf: "center", overflow: "hidden" }}>
      <Canvas
        testID="native-qr"
        style={{ flex: 1 }}
        draw={(c, b) => {
          const [count, bits] = p.value.split(":");
          const n = Number(count) || 21;
          const cell = Math.floor(Math.min(b.width, b.height) / (n + 8));
          const x0 = Math.floor((b.width - cell * n) / 2);
          const y0 = Math.floor((b.height - cell * n) / 2);
          c.fillStyle = "#101516";
          for (let y = 0; y < n; y++) {
            for (let x = 0; x < n; x++) {
              if (bits?.[y * n + x] === "1") c.fillRect(x0 + x * cell, y0 + y * cell, cell, cell);
            }
          }
        }}
      />
    </View>
  );
}

function SheetDragHeader(p: { anim: AnimatedValue; dragHeight: number; onDismiss: () => void; children?: any }) {
  let drag: { id: number; sy: number; at: number } | null = null;
  let rebound: CompositeAnimation | null = null;
  cleanup(() => rebound?.stop());

  function onGrant(e: GestureResponderEvent) {
    rebound?.stop();
    drag = { id: e.identifier, sy: e.pageY, at: performance.now() };
  }

  function onMove(e: GestureResponderEvent) {
    const g = drag;
    if (!g || g.id !== e.identifier) return;
    const dy = Math.max(0, e.pageY - g.sy);
    const next = Math.max(0, Math.min(1, 1 - dy / Math.max(180, p.dragHeight)));
    p.anim.set(next);
  }

  function onEnd(e: GestureResponderEvent, cancelled = false) {
    const g = drag;
    if (!g || g.id !== e.identifier) return;
    drag = null;
    const dy = Math.max(0, e.pageY - g.sy);
    const dt = Math.max(1, performance.now() - g.at);
    if (!cancelled && (dy > p.dragHeight * 0.25 || (dy > 48 && dt < 260))) {
      p.onDismiss();
      return;
    }
    rebound?.stop();
    rebound = springTo(p.anim, 1, SPRINGS.spatialSheet);
  }

  return (
    <View
      onStartShouldSetResponder={() => true}
      onResponderGrant={onGrant}
      onResponderMove={onMove}
      onResponderRelease={(e) => onEnd(e, false)}
      onResponderTerminate={(e) => onEnd(e, true)}
      style={{ gap: 8 }}
    >
      <View style={{ alignItems: "center", paddingTop: 2, paddingBottom: 4 }}>
        <View style={{ width: 38, height: 4, borderRadius: 2, backgroundColor: "rgba(232,230,223,0.26)" }} />
      </View>
      {p.children}
    </View>
  );
}

function QueueSheetContent(p: { s: nativeScreen; accent: string; open: boolean; anim: AnimatedValue; onDismiss: () => void }) {
  const insets = safeAreaInsets();
  const tracks = () => p.s.queueTracks || [];
  const initialIdx = untracked(() => Math.max(0, tracks().findIndex((t) => t.id === p.s.current)));
  const translateY = p.anim.interpolate({ inputRange: [0, 1], outputRange: [440, 0], extrapolate: "clamp" });
  const opacity = p.anim.interpolate({ inputRange: [0, 0.14, 1], outputRange: [0, 1, 1], extrapolate: "clamp" });

  return (
    <View
      testID={p.open ? "queue-sheet" : undefined}
      style={{
        ...sheetChrome,
        height: "62%",
        maxHeight: 540,
        opacity,
        transform: [{ translateY }],
        paddingBottom: Math.max(16, insets().bottom + 8),
      }}
    >
      <SheetDragHeader anim={p.anim} dragHeight={440} onDismiss={p.onDismiss}>
        <View style={{ paddingHorizontal: 20, paddingBottom: 10, borderBottomWidth: 1, borderBottomColor: edge, gap: 3 }}>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
            <Text testID="queue-title" style={{ color: colors.paperBright, fontSize: 17, fontWeight: "700", numberOfLines: 1, flexShrink: 1 }}>
              {p.s.queueTitle || "我喜欢的音乐"}
            </Text>
            <Text style={{ color: ash, fontSize: 12, fontFamily: "monospace" }}>{p.s.queueSize + " 首"}</Text>
            {!!p.s.heartbeatActive && (
              <View
                testID="queue-exit-heartbeat"
                role="button"
                accessible={true}
                focusable={true}
                accessibilityLabel="退出心动模式"
                onPress={() => action("heartbeat-exit", "")}
                pressedStyle={{ opacity: 0.72, transform: [{ scale: 0.95 }] }}
                style={{
                  marginLeft: "auto",
                  paddingHorizontal: 10,
                  paddingVertical: 5,
                  borderRadius: 999,
                  backgroundColor: "rgba(123,181,183,0.16)",
                  borderWidth: 1,
                  borderColor: p.accent,
                }}
              >
                <Text style={{ color: p.accent, fontSize: 11.5, fontWeight: "600" }}>退出心动</Text>
              </View>
            )}
          </View>
          {!!p.s.nextTitle && (
            <Text style={{ color: p.accent, fontSize: 12, numberOfLines: 1 }}>{"下一首 · " + p.s.nextTitle}</Text>
          )}
        </View>
      </SheetDragHeader>
      {tracks().length > 0 ? (
        <List
          each={tracks()}
          keyExtractor={(t, i) => t.id || String(i)}
          estimatedItemSize={65}
          initialScrollIndex={initialIdx}
          style={{ flex: 1 }}
          contentStyle={{ paddingHorizontal: 18, paddingBottom: 12 }}
        >
          {(t, i) => (
            <Track
              data={t()}
              index={i()}
              current={t().id === p.s.current}
              queue={true}
              queueEditable={!!p.s.queueEditable}
              accent={p.accent}
            />
          )}
        </List>
      ) : (
        <View testID="queue-empty" style={{ flex: 1, justifyContent: "center", alignItems: "center", paddingHorizontal: 28, gap: 8 }}>
          <Text style={{ color: paper, fontSize: 16, fontWeight: "600" }}>还没有喜欢的歌</Text>
          <Text style={{ color: ash, fontSize: 13, textAlign: "center", lineHeight: 20 }}>
            点亮红心后，喜欢的歌曲会自动出现在播放队列里。
          </Text>
        </View>
      )}
    </View>
  );
}

function SongSheetContent(p: { s: nativeScreen; accent: string; open: boolean; anim: AnimatedValue; onDismiss: () => void }) {
  const insets = safeAreaInsets();
  const t = () => p.s.sheetTrack;
  const rows = () => p.s.sheetRows || [];
  const translateY = p.anim.interpolate({ inputRange: [0, 1], outputRange: [320, 0], extrapolate: "clamp" });
  const opacity = p.anim.interpolate({ inputRange: [0, 0.14, 1], outputRange: [0, 1, 1], extrapolate: "clamp" });

  return (
    <View
      testID={p.open ? "song-sheet" : undefined}
      style={{
        ...sheetChrome,
        maxHeight: "76%",
        opacity,
        transform: [{ translateY }],
        paddingBottom: Math.max(18, insets().bottom + 10),
      }}
    >
      <SheetDragHeader anim={p.anim} dragHeight={320} onDismiss={p.onDismiss}>
        {!!t()?.title && (
          <View style={{ paddingHorizontal: 20, paddingBottom: 12, borderBottomWidth: 1, borderBottomColor: edge, gap: 4 }}>
            <View style={{ flexDirection: "row", alignItems: "center", gap: 6 }}>
              <Text style={{ color: colors.paperBright, fontSize: 16.5, fontWeight: "700", numberOfLines: 1, flexShrink: 1 }}>
                {t().title}
              </Text>
              {!!t().vip && (
                <View
                  style={{
                    paddingHorizontal: 5.5,
                    paddingVertical: 1.5,
                    borderRadius: 5,
                    backgroundColor: colors.vipBg,
                    borderWidth: 1,
                    borderColor: colors.vipBorder,
                  }}
                >
                  <Text style={{ color: colors.vipFg, fontSize: 9.5, fontWeight: "700", letterSpacing: 0.6, fontFamily: "monospace" }}>
                    VIP
                  </Text>
                </View>
              )}
            </View>
            {!!t().artist && <Text style={{ color: ash, fontSize: 12.5, numberOfLines: 1 }}>{t().artist}</Text>}
          </View>
        )}
      </SheetDragHeader>
      <View style={{ paddingHorizontal: 18 }}>
        {rows().map((d, i) => (
          <Row data={d} index={i} accent={p.accent} />
        ))}
      </View>
    </View>
  );
}

function LoginSheetContent(p: { s: nativeScreen; accent: string; open: boolean; anim: AnimatedValue; onDismiss: () => void }) {
  const insets = safeAreaInsets();
  const s = () => p.s;
  const stage = () => s().auth || "";
  const done = () => stage() === "connected";
  const waiting = () => ["waiting", "scanned"].includes(stage());
  const expired = () => stage() === "expired";
  const translateY = p.anim.interpolate({ inputRange: [0, 1], outputRange: [420, 0], extrapolate: "clamp" });
  const opacity = p.anim.interpolate({ inputRange: [0, 0.14, 1], outputRange: [0, 1, 1], extrapolate: "clamp" });

  return (
    <View
      testID={p.open ? "login-sheet" : undefined}
      style={{
        ...sheetChrome,
        maxHeight: "82%",
        opacity,
        transform: [{ translateY }],
        paddingBottom: Math.max(20, insets().bottom + 12),
      }}
    >
      <SheetDragHeader anim={p.anim} dragHeight={420} onDismiss={p.onDismiss}>
        <View
          style={{
            paddingHorizontal: 20,
            paddingBottom: 10,
            borderBottomWidth: 1,
            borderBottomColor: edge,
            flexDirection: "row",
            alignItems: "center",
            justifyContent: "space-between",
          }}
        >
          <Text style={{ color: colors.paperBright, fontSize: 17, fontWeight: "700" }}>网易云音乐</Text>
          <Text style={{ color: done() ? p.accent : ash, fontSize: 12 }}>
            {done() ? "已登录" : waiting() ? (stage() === "scanned" ? "等待确认" : "扫码登录") : "账号授权"}
          </Text>
        </View>
      </SheetDragHeader>
      <Scroll style={{ maxHeight: 460 }} contentStyle={{ paddingHorizontal: 20, paddingTop: 6, paddingBottom: 8, gap: 12 }}>
        {!!s().problem && <Note text={s().problem} kind="error" />}
        {!!s().notice && <Note text={s().notice} />}
        {!done() && (
          <View style={{ gap: 12 }}>
            {stage() === "waiting" && (
              <Text style={{ color: ash, fontSize: 13.5, lineHeight: 20 }}>保存二维码后，在网易云扫一扫中选图确认</Text>
            )}
            {expired() && <Note text="授权码已过期，请重新获取。" />}
            {!!s().qr && stage() === "waiting" && <QRBlock value={s().qr || ""} />}
            {stage() === "scanned" && (
              <Note text={"已扫码" + (s().handle ? "（" + s().handle + "）" : "") + "，请在网易云音乐点击确认登录。"} />
            )}
            {s().busy && <Note text="正在连接网易云音乐…" />}
            {!waiting() && !s().busy && (
              <Btn
                id="auth-start"
                label={expired() ? "重新获取二维码" : "获取登录二维码"}
                strong={true}
                shade={p.accent}
                run={() => action("auth-start", "")}
              />
            )}
            {!!s().qr && stage() === "waiting" && !s().busy && (
              <Btn id="auth-save-qr" label="保存二维码到相册" strong={true} shade={p.accent} run={() => action("auth-save-qr", "")} />
            )}
            {(stage() === "waiting" || stage() === "scanned") && !s().busy && (
              <Btn
                id="auth-status"
                label="我已确认，检查登录"
                strong={stage() === "scanned"}
                shade={p.accent}
                run={() => action("auth-status", "")}
              />
            )}
            {waiting() && <Btn label="取消本次登录" flat={true} shade={p.accent} run={() => action("auth-cancel", "")} />}
          </View>
        )}
        {done() && (
          <View style={{ gap: 12 }}>
            <Note text={"已登录 · " + (s().handle || "网易云音乐")} />
            <Btn
              id="auth-playlists"
              label="打开我的网易云歌单"
              strong={true}
              shade={p.accent}
              run={() => action("nav-account", "cloud")}
            />
            <Btn id="auth-logout" label="退出登录" run={() => action("auth-logout", "")} />
          </View>
        )}
      </Scroll>
    </View>
  );
}

export function SheetOverlay(p: { s: nativeScreen; kind: string; accent: string; anim: AnimatedValue; open: boolean }) {
  const backdropID = () => (p.open ? p.kind + "-backdrop" : undefined);
  const dismiss = () => action(p.kind === "queue" ? "close-queue" : "close-sheet", "");
  const backdropOpacity = p.anim.interpolate({ inputRange: [0, 1], outputRange: [0, 1], extrapolate: "clamp" });

  return (
    <View
      style={{
        position: "absolute",
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        justifyContent: "flex-end",
        pointerEvents: p.open ? "auto" : "none",
      }}
    >
      <View
        testID={backdropID()}
        role="button"
        accessible={p.open}
        accessibilityLabel="关闭弹窗"
        onPress={dismiss}
        style={{
          position: "absolute",
          top: 0,
          left: 0,
          right: 0,
          bottom: 0,
          backgroundColor: "rgba(5,7,9,0.64)",
          opacity: backdropOpacity,
        }}
      />
      {p.kind === "queue" && <QueueSheetContent s={p.s} accent={p.accent} open={p.open} anim={p.anim} onDismiss={dismiss} />}
      {p.kind === "song" && <SongSheetContent s={p.s} accent={p.accent} open={p.open} anim={p.anim} onDismiss={dismiss} />}
      {p.kind === "login" && <LoginSheetContent s={p.s} accent={p.accent} open={p.open} anim={p.anim} onDismiss={dismiss} />}
    </View>
  );
}

export function ConfirmDialog(p: {
  idPrefix: string;
  title: string;
  body: string;
  confirmLabel: string;
  anim: AnimatedValue;
  open: boolean;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  const backdropOpacity = p.anim.interpolate({ inputRange: [0, 1], outputRange: [0, 1], extrapolate: "clamp" });
  const cardOpacity = p.anim.interpolate({ inputRange: [0, 0.45, 1], outputRange: [0, 1, 1], extrapolate: "clamp" });
  const cardY = p.anim.interpolate({ inputRange: [0, 1], outputRange: [18, 0], extrapolate: "clamp" });
  const cardScale = p.anim.interpolate({ inputRange: [0, 1], outputRange: [0.94, 1], extrapolate: "clamp" });

  return (
    <View
      style={{
        position: "absolute",
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        justifyContent: "center",
        alignItems: "center",
        paddingHorizontal: 28,
        pointerEvents: p.open ? "auto" : "none",
      }}
    >
      <View
        testID={p.open ? p.idPrefix + "-backdrop" : undefined}
        role="button"
        accessible={p.open}
        accessibilityLabel="取消"
        onPress={p.onCancel}
        style={{
          position: "absolute",
          top: 0,
          left: 0,
          right: 0,
          bottom: 0,
          backgroundColor: "rgba(5,7,9,0.68)",
          opacity: backdropOpacity,
        }}
      />
      <View
        testID={p.open ? p.idPrefix + "-confirm-dialog" : undefined}
        style={{
          width: "100%",
          maxWidth: 340,
          opacity: cardOpacity,
          transform: [{ translateY: cardY }, { scale: cardScale }],
          backgroundColor: colors.dialog,
          borderRadius: 22,
          borderWidth: 1,
          borderColor: colors.edgeStrong,
          padding: 22,
          gap: 14,
        }}
      >
        <Text style={{ color: colors.paperBright, fontSize: 17.5, fontWeight: "700" }}>{p.title}</Text>
        <Text style={{ color: ash, fontSize: 13.5, lineHeight: 21 }}>{p.body}</Text>
        <View style={{ flexDirection: "row", justifyContent: "flex-end", gap: 10, paddingTop: 4 }}>
          <Btn id={p.idPrefix + "-cancel"} label="取消" run={p.onCancel} />
          <View
            testID={p.idPrefix + "-confirm"}
            role="button"
            accessible={true}
            focusable={true}
            accessibilityLabel={p.confirmLabel}
            onPress={p.onConfirm}
            pressedStyle={{ opacity: 0.75 }}
            focusVisibleStyle={{ borderWidth: 1, borderColor: "#F6DDD6" }}
            style={{
              paddingHorizontal: 18,
              minHeight: 44,
              borderRadius: 22,
              backgroundColor: colors.danger,
              justifyContent: "center",
              alignItems: "center",
            }}
          >
            <Text style={{ color: colors.bg, fontSize: 14, fontWeight: "700", letterSpacing: 0.3 }}>{p.confirmLabel}</Text>
          </View>
        </View>
      </View>
    </View>
  );
}
