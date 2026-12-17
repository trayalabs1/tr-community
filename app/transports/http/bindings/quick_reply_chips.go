package bindings

import (
	"github.com/Southclaws/storyden/app/resources/post/thread"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

var progressSuccessStoryChips = []string{
	"Amazing progress ✨",
	"So happy for you 💚",
	"Keep going 💪",
	"Mera bhi din aayega 😄",
	"Agla number mera 😭🔥",
	"Dilli ab door nahi 🛣️✨",
}

var buildAHabitChips = []string{
	"Great consistency 🔥",
	"Keep the streak going 🔁",
	"You're doing great 💪",
	"Chalte raho 💪",
	"Manzil paas hai 🔥✨",
}

const doubtChannelSlug = "traya-explorers"

var doubtChannelSlugs = map[string]bool{
	doubtChannelSlug:         true,
	"traya-womens-community": true,
}

var doubtChannelChips = []string{
	"Same doubt 🤔",
	"Helpful 👍",
}

func quickReplyChipsFor(t *thread.Thread) *openapi.QuickReplyChips {
	// build_a_habit: identified by meta.post_category == "BAH"; no sentiment gate.
	if cat, _ := t.Meta["post_category"].(string); cat == "BAH" {
		return cloneChips(buildAHabitChips)
	}

	if ch, ok := t.Channel.Get(); ok && doubtChannelSlugs[ch.Slug] {
		return cloneChips(doubtChannelChips)
	}

	// progress_success_story: AI-classified, gated on positive sentiment.
	tag, ok := t.SentimentTag.Get()
	if !ok || tag != "positive" {
		return nil
	}
	topic, ok := t.Category.Get()
	if !ok || topic != "progress_success_story" {
		return nil
	}
	return cloneChips(progressSuccessStoryChips)
}

func cloneChips(in []string) *openapi.QuickReplyChips {
	out := make([]string, len(in))
	copy(out, in)
	return &openapi.QuickReplyChips{Candidates: out}
}
