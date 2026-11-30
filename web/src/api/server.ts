import { cookies } from "next/headers";
import { notFound } from "next/navigation";

import { RequestError, buildRequest, buildResult } from "./common";

// Server side variant of fetcher that includes SSR cookies.

type Options = RequestInit & {
  method: string;
};

// Orval fetch generated code is a bit different to SWR fetcher for some reason.
type Result<T> = {
  data: T;
  status: number;
};

export const ssrCached = { cache: "force-cache", revalidate: 60 } as const;

export const fetcher = async <T>(
  url: string,
  { method, ...opts }: Options,
): Promise<T> => {
  const { headers: requestHeaders, ...requestInit } = opts;
  const headers = Object.fromEntries(new Headers(requestHeaders).entries());

  const req = buildRequest({
    url,
    headers,
    method: method as any,
    data: requestInit.body,
    cache: "no-store",
    ...requestInit,
  });

  req.headers.set("Cookie", await getCookieHeader());

  const response = await fetch(req);

  try {
    const result = await buildResult<T>(response);

    // Orval generated types are incorrect here. For some reason it generates a
    // struct with a `data` field, but the actual result type is just the data.
    // However the generated caller passes T as Promise<T> so we need to cast it.
    return { data: result, status: response.status } as T;
  } catch (e) {
    if (e instanceof RequestError && e.status === 404) {
      notFound();
    }
    throw e;
  }
};

async function getCookieHeader(): Promise<string> {
  const c = await cookies();
  const session = c.get("storyden-session");
  if (!session) return "";
  return `${session.name}=${session.value}`;
}
