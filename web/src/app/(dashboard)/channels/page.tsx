import Link from "next/link";
import { redirect } from "next/navigation";

import { channelList } from "@/api/openapi-server/channels";
import { ssrCached } from "@/api/server";
import { notificationList } from "@/api/openapi-server/notifications";
import { collectionList } from "@/api/openapi-server/collections";
import { getServerSession } from "@/auth/server-session";
import { BookmarkButton } from "@/components/channel/BookmarkButton";
import { ChannelCard } from "@/components/channel/ChannelCard";
import { ChannelCreateTrigger } from "@/components/channel/ChannelCreate/ChannelCreateTrigger";
import { NotificationButton } from "@/components/channel/NotificationButton";
import { Heading } from "@/components/ui/heading";
import { HStack, LStack, VStack, styled } from "@/styled-system/jsx";
import { canCreateChannels } from "@/lib/channel/server-permissions";
import { TRAYA_COLORS } from "@/theme/traya-colors";
import { SELF_AVATAR_COLOR } from "@/utils/avatar-colors";
import { PINNED_CHANNEL_SLUGS } from "@/lib/channel/pinned";

const isJourneyChannel = (channelName: string): boolean => {
  const lowerName = channelName.toLowerCase();
  return /\bmonths?\b/.test(lowerName);
};

const isPinnedChannel = (channelName: string): boolean => {
  const lowerName = channelName.toLowerCase();
  return PINNED_CHANNEL_SLUGS.includes(lowerName);
};

export default async function ChannelsPage() {
  const session = await getServerSession();
  if (!session) redirect("/");
  const { data: channels } = await channelList(ssrCached);
  const { data: notifications } = await notificationList({ status: ["unread"], page: "1" });
  const { data: collections } = await collectionList({});

  const hasUnreadNotifications = (notifications?.notifications?.length ?? 0) > 0;
  const bookmarkCount = collections?.collections?.length ?? 0;
  const userCanCreateChannels = canCreateChannels(session);

  const journeyChannels = channels.channels.filter(
    (channel) => channel.slug === "general" || isPinnedChannel(channel.slug) || isJourneyChannel(channel.name)
  );
  const topicChannels = channels.channels.filter(
    (channel) => channel.slug !== "general" && !isJourneyChannel(channel.name)
  );

  return (
    <LStack gap="0" mt="0" position="relative">
      {/* Mobile Header */}
      <HStack
        display={{ base: "flex", md: "none" }}
        alignItems="center"
        gap="3"
        p="4"
        borderBottomWidth="thin"
        borderBottomColor="border.default"
        justifyContent="space-between"
        mt="0"
        bg="white"
        style={{
          width: "calc(100%)",
          borderBottomColor: TRAYA_COLORS.neutral.border,
        }}
      >
        <Link
          href={`/m/${session.handle}`}
          style={{
            textDecoration: "none",
            display: "flex",
            flex: 1,
            alignItems: "center",
            gap: "0.75rem",
            cursor: "pointer",
          }}
        >
          <styled.div
            w="10"
            h="10"
            rounded="full"
            display="flex"
            alignItems="center"
            justifyContent="center"
            flexShrink="0"
            style={{
              background: SELF_AVATAR_COLOR,
              lineHeight: "1",
            }}
          >
            <styled.span
              fontSize="sm"
              fontWeight="bold"
              style={{ color: "#404040" }}
            >
              {( session.handle)
                .split(" ")
                .map((n: string) => n[0])
                .join("")
                .toUpperCase()
                .slice(0, 2)}
            </styled.span>
          </styled.div>
          <VStack alignItems="start" gap="0.5" width="full">
            <styled.h3
              fontWeight="semibold"
              color="fg.default"
              style={{
                margin: "0",
                fontSize: "16px",
                textTransform: "capitalize"
              }}
            >
              { session.handle}
            </styled.h3>
            <HStack gap="1" alignItems="center">
              <styled.span
                fontSize="xs"
                fontWeight="medium"
                style={{
                  color: TRAYA_COLORS.primary,
                  margin: "0",
                }}
              >
                {session.roles?.[0]?.name || "Member"}
              </styled.span>
              <styled.span
                style={{
                  width: "2px",
                  height: "2px",
                  borderRadius: "50%",
                  background: TRAYA_COLORS.neutral.textMuted,
                }}
              />
              <styled.span
                fontSize="xs"
                color="fg.muted"
                style={{
                  color: TRAYA_COLORS.neutral.text,
                  margin: "0",
                }}
              >
                {Math.floor(
                  (Date.now() - new Date(session.createdAt).getTime()) / (1000 * 60 * 60 * 24)
                )} days active
              </styled.span>
            </HStack>
          </VStack>
        </Link>
        <HStack gap="2" flexShrink="0">
          <BookmarkButton count={bookmarkCount} />
          <NotificationButton hasUnread={hasUnreadNotifications} />
        </HStack>
      </HStack>

      {/* Mobile Create Button - Fixed Bottom Right */}
      {userCanCreateChannels && (
        <styled.div
          display={{ base: "flex", md: "none" }}
          position="fixed"
          style={{
            bottom: "calc(1.5rem + 64px)",
            right: "1.5rem",
            zIndex: 10,
          }}
        >
          <ChannelCreateTrigger
            hideLabel
            size="lg"
            rounded="full"
            style={{
              background: TRAYA_COLORS.gradient,
              color: "#ffffff",
              width: "3rem",
              height: "3rem",
              padding: "0",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          />
        </styled.div>
      )}

      <LStack gap="6" p="4" width="full">
        {/* Desktop Header */}
        <HStack justifyContent="space-between" width="full" display={{ base: "none", md: "flex" }} alignItems="center">
          <Heading as="h1" size="2xl" style={{ color: TRAYA_COLORS.primary }}>
            Channels
          </Heading>
          <HStack gap="3" alignItems="center">
            {userCanCreateChannels && <ChannelCreateTrigger size="sm" />}
          </HStack>
        </HStack>

        {channels.channels.length > 0 ? (
        <VStack alignItems="start" gap="8" width="full" display="flex">
          {/* Your Journey Stage */}
          {journeyChannels.length > 0 && (
            <VStack alignItems="start" gap="4" width="full">
              <Heading as="h2" size="md" color="fg.subtle">
                Your Journey Stage
              </Heading>
              <VStack alignItems="start" gap="3" width="full">
                {journeyChannels.map((channel) => (
                  <Link
                    key={channel.id}
                    href={`/channels/${channel.id}`}
                    style={{ width: "100%", textDecoration: "none" }}
                  >
                    <ChannelCard
                      id={channel.id}
                      name={channel.name}
                      member_count={channel.member_count}
                      icon={channel.icon}
                      isCohort={true}
                    />
                  </Link>
                ))}
              </VStack>
            </VStack>
          )}

{/* Topics - Hidden for now
          {topicChannels.length > 0 && (
            <VStack alignItems="start" gap="4" width="full">
              <Heading as="h2" size="md" color="fg.subtle">
                Topics
              </Heading>
              <VStack alignItems="start" gap="3" width="full">
                {topicChannels.map((channel) => (
                  <Link
                    key={channel.id}
                    href={`/channels/${channel.id}`}
                    style={{ width: "100%", textDecoration: "none" }}
                  >
                    <ChannelCard
                      id={channel.id}
                      name={channel.name}
                      member_count={channel.member_count}
                      icon={channel.icon}
                      isCohort={false}
                    />
                  </Link>
                ))}
              </VStack>
            </VStack>
          )}
*/}
        </VStack>
      ) : (
        <styled.div
          p="8"
          textAlign="center"
          color="fg.muted"
          borderRadius="md"
          width="full"
          style={{ border: "1px solid var(--colors-border-default)" }}
        >
          No channels available
        </styled.div>
      )}
      </LStack>
    </LStack>
  );
}
