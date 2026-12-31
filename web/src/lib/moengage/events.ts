export const EVENTS = {
  community_onboarding_landed: {},
  community_enter_clicked: {},
  community_name_filled: { optional: ["community_name"] },
  community_landed_home: {},
  community_home_profile_clicked: {},
  community_home_saved_clicked: {},
  community_home_notifications_clicked: {},
  community_name_changed: { optional: ["new_community_name"] },
  community_search_clicked: {},
  community_search_done: { optional: ["search_query", "results_count"] },
  community_info_clicked: {},
  community_my_posts_clicked: {},
  community_post_clicked: { optional: ["channel_id", "post_type"] },
  community_create_post_clicked: { optional: ["channel_id", "source"] },
  community_share_experience_prompt_clicked: { optional: ["channel_id"] },
  community_component_clicked: {
    optional: ["component_name", "category_selected", "channel_id"],
  },
  community_submit_for_review: {
    optional: ["post_length", "has_attachments", "has_mentions", "channel_id"],
  },
  community_card_reply: {
    optional: ["post_id", "reply_length", "channel_id", "opened_from"],
  },
  community_card_replied_to: { optional: ["post_id", "replier_id", "channel_id"] },
  community_card_like: { optional: ["post_id", "channel_id", "opened_from"] },
  community_card_liked_to: { optional: ["post_id", "liker_id", "channel_id"] },
  community_card_save: { optional: ["post_id", "action", "channel_id"] },
  community_admin_approved: {
    optional: ["post_id", "approved_post_owner_id", "channel_id"],
  },
  community_admin_replied: {
    optional: ["post_id", "reply_length", "post_owner_id", "channel_id"],
  },
  community_view_post_clicked: {
    optional: ["reply_id", "channel_id"],
  },
  community_dismiss_clicked: {
    optional: ["reply_id", "channel_id"],
  },
  share_post_community: {
    optional: ["post_type", "channel_id"],
  },
  app_component_item_viewed: {
    optional: [
      "page_name",
      "component_name",
      "user_gender",
      "post_id",
      "channel_id",
      "items_shown",
    ],
  },
  app_component_item_clicked: {
    optional: [
      "page_name",
      "component_name",
      "click_action",
      "user_gender",
      "htu_screen",
      "post_id",
      "similar_post_id",
      "position",
      "channel_id",
      "items_shown",
    ],
  },
} as const;

export type EventName = keyof typeof EVENTS;
