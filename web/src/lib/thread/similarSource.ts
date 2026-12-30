export const SIMILAR_SOURCE_PARAM = "src=similar";

export function openedFrom() {
  const src = new URLSearchParams(window.location.search).get("src");

  return src === "similar" ? "similar_posts" : undefined;
}
