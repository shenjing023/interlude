import { Animated, Easing, reduceMotion } from "nsgo";
import type { AnimatedValue, CompositeAnimation } from "nsgo";

/**
 * Dual-track motion tokens inspired by Material 3 Expressive & Animate UI:
 * - Spatial springs: position, scale, and gesture handoff (interruptible & retargetable).
 * - Effects timings: opacity and dim layers (zero overshoot, crisp settle).
 */
export const SPRINGS = {
  snappy: { stiffness: 420, damping: 24, mass: 0.9 },
  card: { stiffness: 320, damping: 28, mass: 1 },
  sheet: { stiffness: 300, damping: 32, mass: 1 },
  spatialPage: { stiffness: 310, damping: 32, mass: 1 },
  spatialPill: { stiffness: 360, damping: 30, mass: 0.9 },
  spatialSheet: { stiffness: 300, damping: 32, mass: 1 },
} as const;

export const EFFECTS = {
  fast: 135,
  default: 165,
  leave: 130,
} as const;

export type SpringPreset = (typeof SPRINGS)[keyof typeof SPRINGS];

export function springTo(
  val: AnimatedValue,
  toValue: number,
  preset: SpringPreset = SPRINGS.spatialSheet,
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
  duration: number = EFFECTS.default,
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
