import "server-only";

import { getInfo } from "@/api/openapi-server/misc";
import { ssrCached } from "@/api/server";

import { DefaultSettings, Settings, parseSettings } from "./settings";

export async function getSettings(): Promise<Settings> {
  try {
    const { data } = await getInfo(ssrCached);
    return parseSettings(data);
  } catch (e) {
    return DefaultSettings;
  }
}
