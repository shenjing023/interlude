import { Animated, Easing, reduceMotion } from "nsgo";
import type { AnimatedValue, CompositeAnimation } from "nsgo";

/**
 * Calibrated spring physics presets inspired by Stringers motion tiers:
 * - snappy: crisp tactile feedback (buttons, like pop, play toggle)
 * - card:   settled spatial motion (tab pill glide, dialogs, toasts)
 * - sheet:  smooth damped glide (bottom sheets, lyrics stage, player reveal)
 */
export const SPRINGS = {
  snappy: { stiffness: 420, damping: 24, mass: 0.9 },
  card: { stiffness: 320, damping: 26, mass: 1 },
  sheet: { stiffness: 260, damping: 28, mass: 1 },
} as const;

export type SpringPreset = (typeof SPRINGS)[keyof typeof SPRINGS];

export function springTo(
  val: AnimatedValue,
  toValue: number,
  preset: SpringPreset = SPRINGS.sheet,
  onDone?: (finished: boolean) => void
): CompositeAnimation | null {
  if (reduceMotion()) {
    val.set(toValue);
    onDone?.(true);
    return null;
  }
  const anim = Animated.spring(val, { toValue, ...preset });
  anim.start(({ finished }) => onDone?.(finished));
  return anim;
}

export function timingTo(
  val: AnimatedValue,
  toValue: number,
  duration: number,
  onDone?: (finished: boolean) => void
): CompositeAnimation | null {
  if (reduceMotion()) {
    val.set(toValue);
    onDone?.(true);
    return null;
  }
  const anim = Animated.timing(val, { toValue, duration, easing: Easing.out(Easing.cubic) });
  anim.start(({ finished }) => onDone?.(finished));
  return anim;
}

/**
 * Instant kick + spring settle back to 1.0 (e.g. heart pop > 1, button bounce < 1).
 * Runs purely on the native AnimatedValue without triggering JS signal re-renders.
 */
export function springPop(val: AnimatedValue, kick: number): CompositeAnimation | null {
  if (reduceMotion()) {
    val.set(1);
    return null;
  }
  val.set(kick);
  const anim = Animated.spring(val, { toValue: 1, ...SPRINGS.snappy });
  anim.start();
  return anim;
}
