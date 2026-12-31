import { MessageCircle } from "lucide-react";
import Link from "next/link";

import { LikeIcon } from "@/components/ui/icons/Like";
import { HStack, styled } from "@/styled-system/jsx";

import { Props, useSimilarQuestions } from "./useSimilarQuestions";

const CommentIcon = styled(MessageCircle);

export function SimilarQuestions(props: Props) {
  const { threads, activeIndex, hrefFor, handleClick, handleScroll } =
    useSimilarQuestions(props);

  if (threads.length === 0) {
    return null;
  }

  return (
    <styled.section
      py="6"
      bg="[#F0F0F0]"
      aria-labelledby="similar-questions-title"
    >
      <styled.h3
        id="similar-questions-title"
        fontSize="[20px]"
        lineHeight="[28px]"
        fontWeight="semibold"
        color="[#2D2D2D]"
        px="4"
        mb="3"
      >
        Similar questions
      </styled.h3>

      <styled.ul
        display="flex"
        gap="[10px]"
        overflowX="auto"
        scrollSnapType="x"
        scrollSnapStrictness="mandatory"
        scrollPaddingInline="4"
        px="4"
        scrollbar="hidden"
        onScroll={handleScroll}
      >
        {threads.map((thread, position) => (
          <styled.li
            key={thread.id}
            flexShrink="0"
            width="[86%]"
            scrollSnapAlign="start"
          >
            <Link
              href={hrefFor(thread)}
              onClick={() => handleClick(thread, position)}
              style={{ display: "block", height: "100%" }}
            >
              <styled.article
                display="flex"
                flexDirection="column"
                alignItems="flex-start"
                gap="3"
                height="full"
                p="4"
                bg="[#FFFFFF]"
                borderRadius="[16px]"
                color="[#404040]"
              >
                <styled.span
                  px="3"
                  py="1"
                  borderRadius="full"
                  bg="[#EDF5F1]"
                  color="[#4A8A65]"
                  fontSize="[12px]"
                  lineHeight="[16px]"
                  fontWeight="bold"
                >
                  Hair Coach answered
                </styled.span>
                <styled.p
                  fontSize="[16px]"
                  lineHeight="[20px]"
                  fontWeight="bold"
                  lineClamp="2"
                >
                  {thread.title}
                </styled.p>
                <styled.p
                  fontSize="[14px]"
                  lineHeight="[20px]"
                  color="[#5C5C5C]"
                  lineClamp="2"
                >
                  <styled.span fontWeight="bold" color="[#4A8A65]">
                    Hair Coach:
                  </styled.span>{" "}
                  {thread.answer}
                </styled.p>
                <HStack gap="4" mt="auto" fontSize="[14px]" color="[#5C5C5C]">
                  <HStack gap="1" aria-label={`${thread.likes} likes`}>
                    <LikeIcon width="5" height="5" />
                    {thread.likes}
                  </HStack>
                  <HStack gap="1" aria-label={`${thread.comments} comments`}>
                    <CommentIcon width="5" height="5" />
                    {thread.comments}
                  </HStack>
                </HStack>
              </styled.article>
            </Link>
          </styled.li>
        ))}
      </styled.ul>

      <HStack justify="center" gap="[6px]" mt="3" aria-hidden="true">
        {threads.map((thread, position) => (
          <styled.span
            key={thread.id}
            height="[6px]"
            width={position === activeIndex ? "[16px]" : "[6px]"}
            borderRadius="full"
            bg={position === activeIndex ? "[#404040]" : "[#C8C8C8]"}
          />
        ))}
      </HStack>
    </styled.section>
  );
}
