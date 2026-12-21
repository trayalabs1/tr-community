import { test } from "uvu";
import * as assert from "uvu/assert";

import { buildLearningURL } from "./token";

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

test.run();
