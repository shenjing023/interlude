import type { ViewStyle } from "nsgo";
import { singleTheme } from "./themes";

export const colors = {
  bg: "#0B0D0F",
  card: "#13171C",
  surface: "#12161B",
  dialog: "#161B22",
  input: "#161B21",
  hairline: "#171B21",
  edge: "rgba(255,255,255,0.08)",
  edgeStrong: "rgba(255,255,255,0.12)",
  paper: "#E8E6DF",
  paperBright: "#F2F0E8",
  ash: "#868C95",
  muted: "#666D77",
  danger: "#E06D5E",
  vipFg: "#E4B86A",
  vipBg: "rgba(228,184,106,0.14)",
  vipBorder: "rgba(228,184,106,0.38)",
  accentTint: "rgba(123,181,183,0.14)",
  accentBorder: "rgba(123,181,183,0.32)",
} as const;

export const dark = colors.bg;
export const card = colors.card;
export const edge = colors.edge;
export const hairline = colors.hairline;
export const paper = colors.paper;
export const ash = colors.ash;

export const row: ViewStyle = {
  flexDirection: "row",
  alignItems: "center",
  justifyContent: "space-between",
};

export const fill: ViewStyle = {
  position: "absolute",
  left: 0,
  right: 0,
  top: 0,
  bottom: 0,
};

export const sheetChrome: ViewStyle = {
  backgroundColor: colors.surface,
  borderTopLeftRadius: 26,
  borderTopRightRadius: 26,
  borderTopWidth: 1,
  borderLeftWidth: 1,
  borderRightWidth: 1,
  borderColor: "rgba(255,255,255,0.11)",
  paddingTop: 10,
  gap: 8,
};

export function tint(_key?: string): string {
  return singleTheme.accent;
}

export function formatTime(seconds: number): string {
  const n = Math.max(0, Math.floor(seconds || 0));
  return String(Math.floor(n / 60)).padStart(2, "0") + ":" + String(n % 60).padStart(2, "0");
}
