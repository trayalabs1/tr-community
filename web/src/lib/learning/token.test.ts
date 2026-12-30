import { test } from "uvu";
import * as assert from "uvu/assert";

import { buildLearningURL, readTrayaToken, saveTrayaToken } from "./token";

const original = process.env["NEXT_PUBLIC_LEARNING_URL"];

test.before.each(() => {
  process.env["NEXT_PUBLIC_LEARNING_URL"] = "https://learning.example.com/";
});

test.after(() => {
  if (original === undefined) delete process.env["NEXT_PUBLIC_LEARNING_URL"];
  else process.env["NEXT_PUBLIC_LEARNING_URL"] = original;
});

test("puts the token in the path with embed flags", () => {
  assert.is(
    buildLearningURL("abc.def", "traya_heroes"),
    "https://learning.example.com/abc.def?version=v2&cross=no&preventBack=true&hideHeader=true&section=traya_heroes",
  );
});

test("omits the token path when signed out", () => {
  assert.is(
    buildLearningURL(null),
    "https://learning.example.com?version=v2&cross=no&preventBack=true&hideHeader=true",
  );
});

test("returns null when not configured", () => {
  delete process.env["NEXT_PUBLIC_LEARNING_URL"];
  assert.is(buildLearningURL("abc"), null);
});

function stubWindow() {
  const makeStore = () => {
    const data = new Map<string, string>();
    return {
      getItem: (k: string) => data.get(k) ?? null,
      setItem: (k: string, v: string) => void data.set(k, v),
    };
  };
  const session = makeStore();
  const local = makeStore();
  (globalThis as unknown as { window: unknown }).window = { sessionStorage: session, localStorage: local };
  return { session, local };
}

test("stores the token in sessionStorage only", () => {
  const { session, local } = stubWindow();
  saveTrayaToken("abc.def");
  assert.is(session.getItem("traya_token"), "abc.def");
  assert.is(local.getItem("traya_token"), null);
  assert.is(readTrayaToken(), "abc.def");
});

test("reads null when nothing is stored", () => {
  stubWindow();
  assert.is(readTrayaToken(), null);
});

test.run();
