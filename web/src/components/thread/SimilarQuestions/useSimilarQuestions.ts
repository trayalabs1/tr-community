import { UIEvent, useEffect, useRef, useState } from "react";

import { useThreadSimilarList } from "@/api/openapi-client/threads";
import { SimilarThread, ThreadReference } from "@/api/openapi-schema";
import { useEventTracking } from "@/lib/moengage/useEventTracking";
import { SIMILAR_SOURCE_PARAM } from "@/lib/thread/similarSource";

const COMPONENT = {
  page_name: "community",
  component_name: "community_similar_posts",
};

export type Props = {
  thread: ThreadReference;
  channelID?: string;
};

export function useSimilarQuestions({ thread, channelID }: Props) {
  const { data } = useThreadSimilarList(thread.slug);
  const { trackEvent } = useEventTracking();
  const trackedFor = useRef<string>(undefined);
  const [activeIndex, setActiveIndex] = useState(0);

  const count = data?.threads.length;

  useEffect(() => {
    if (count === undefined || trackedFor.current === thread.id) {
      return;
    }
    trackedFor.current = thread.id;

    trackEvent("app_component_item_viewed", {
      ...COMPONENT,
      post_id: thread.id,
      channel_id: channelID,
      items_shown: count,
    });
  }, [count, thread.id, channelID, trackEvent]);

  function hrefFor(similar: SimilarThread) {
    const path = channelID
      ? `/channels/${channelID}/threads/${similar.slug}`
      : `/t/${similar.slug}`;

    return `${path}?${SIMILAR_SOURCE_PARAM}`;
  }

  function handleClick(similar: SimilarThread, position: number) {
    trackEvent("app_component_item_clicked", {
      ...COMPONENT,
      click_action: "similar_post_clicked",
      post_id: thread.id,
      similar_post_id: similar.id,
      position,
      channel_id: channelID,
      items_shown: count,
    });
  }

  function handleScroll({ currentTarget }: UIEvent<HTMLUListElement>) {
    const { scrollLeft, scrollWidth, clientWidth, children } = currentTarget;
    const [first, second] = children as HTMLCollectionOf<HTMLElement>;
    if (!first || !second) {
      return;
    }

    const atEnd = scrollLeft + clientWidth >= scrollWidth - 1;
    const step = second.offsetLeft - first.offsetLeft;

    setActiveIndex(atEnd ? children.length - 1 : Math.round(scrollLeft / step));
  }

  return {
    activeIndex,
    handleScroll,
    threads: data?.threads ?? [],
    hrefFor,
    handleClick,
  };
}
