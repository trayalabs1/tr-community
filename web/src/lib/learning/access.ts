const CASE_ID_FIRST_CHARS = ["0", "1", "2", "3", "4", "5", "a", "b"];
const EXPLORE_CHANNEL_SLUGS = ["month-1-warriors", "month-1-heroines"];

export function canSeeExplore(
  caseId: unknown,
  channelSlug: string | undefined,
  isAdmin = false,
): boolean {
  if (isAdmin) return false;
  if (typeof caseId !== "string" || !channelSlug) return false;
  if (!EXPLORE_CHANNEL_SLUGS.includes(channelSlug)) return false;

  const normalised = caseId.toLowerCase();
  return CASE_ID_FIRST_CHARS.includes(normalised.charAt(0));
}
