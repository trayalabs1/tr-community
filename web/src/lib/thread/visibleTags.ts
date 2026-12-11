const HIDDEN_TAG_NAMES = new Set(["archived"]);

export function visibleTags<T extends { name: string }>(
  tags: T[] | undefined,
): T[] {
  return (tags ?? []).filter(
    (tag) => !HIDDEN_TAG_NAMES.has(tag.name.trim().toLowerCase()),
  );
}
