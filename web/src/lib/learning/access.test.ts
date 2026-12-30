import { test } from "uvu";
import * as assert from "uvu/assert";

import { canSeeExplore } from "./access";

test("allows case ids starting with 0-5, a or b in a month 1 channel", () => {
  for (const first of ["0", "1", "2", "3", "4", "5", "a", "b"]) {
    assert.is(canSeeExplore(`${first}7c1-1111-2222`, "month-1-warriors"), true, first);
  }
  assert.is(canSeeExplore("A7c1-1111", "month-1-warriors"), true);
});

test("rejects case ids starting with other characters", () => {
  for (const first of ["6", "7", "8", "9", "c", "d", "e", "f"]) {
    assert.is(canSeeExplore(`${first}7c1-1111-2222`, "month-1-warriors"), false, first);
  }
});

test("rejects a test case id in another channel", () => {
  assert.is(canSeeExplore("0abc-1111", "month-2-titans"), false);
});

test("rejects other case ids in a month 1 channel", () => {
  assert.is(canSeeExplore("", "month-1-warriors"), false);
});

test("rejects missing case id or channel", () => {
  assert.is(canSeeExplore(undefined, "month-1-warriors"), false);
  assert.is(canSeeExplore(null, "month-1-warriors"), false);
  assert.is(canSeeExplore("0abc", undefined), false);
});

test("rejects admins even when case id and channel match", () => {
  assert.is(canSeeExplore("0abc-1111", "month-1-warriors", true), false);
  assert.is(canSeeExplore("0abc-1111", "month-1-warriors", false), true);
});

test("rejects the female month 1 channel", () => {
  assert.is(canSeeExplore("0abc-1111", "month-1-heroines"), false);
});

test.run();
