import Link from "next/link";

import { LikeIcon } from "@/components/ui/icons/Like";
import { MessageSquareIcon } from "@/components/ui/icons/MessageSquare";
import { HStack, styled } from "@/styled-system/jsx";

import { Props, useSimilarQuestions } from "./useSimilarQuestions";

export function SimilarQuestions(props: Props) {
  const { threads, hrefFor, handleClick } = useSimilarQuestions(props);

  if (threads.length === 0) {
    return null;
  }

  return (
    <styled.section py="4" px="4" aria-labelledby="similar-questions-title">
      <styled.h3
        id="similar-questions-title"
        fontSize="lg"
        fontWeight="semibold"
        mb="3"
      >
        Similar questions
      </styled.h3>

      <styled.ul
        display="flex"
        gap="3"
        overflowX="auto"
        scrollSnapType="x"
        scrollSnapStrictness="mandatory"
        pb="2"
      >
        {threads.map((thread, position) => (
          <styled.li
            key={thread.id}
            flexShrink="0"
            width="[80%]"
            scrollSnapAlign="start"
          >
            <Link
              href={hrefFor(thread)}
              onClick={() => handleClick(thread, position)}
            >
              <styled.article
                display="flex"
                flexDirection="column"
                gap="2"
                height="full"
                p="3"
                borderWidth="thin"
                borderColor="border.default"
                borderRadius="lg"
              >
                <styled.p fontWeight="medium" lineClamp="2">
                  {thread.title}
                </styled.p>
                <styled.span
                  fontSize="xs"
                  fontWeight="semibold"
                  color="fg.muted"
                >
                  Hair Coach answered
                </styled.span>
                <styled.p fontSize="sm" color="fg.muted" lineClamp="1">
                  {thread.answer}
                </styled.p>
                <HStack gap="4" mt="auto" fontSize="sm" color="fg.muted">
                  <HStack gap="1" aria-label={`${thread.likes} likes`}>
                    <LikeIcon width="4" height="4" />
                    {thread.likes}
                  </HStack>
                  <HStack gap="1" aria-label={`${thread.comments} comments`}>
                    <MessageSquareIcon width="4" height="4" />
                    {thread.comments}
                  </HStack>
                </HStack>
              </styled.article>
            </Link>
          </styled.li>
        ))}
      </styled.ul>
    </styled.section>
  );
}
