"use client";

import { styled } from "@/styled-system/jsx";

export type FeedTab = "feed" | "explore";

const TABS: { value: FeedTab; label: string }[] = [
  { value: "feed", label: "MY FEED" },
  { value: "explore", label: "EXPLORE" },
];

type Props = {
  value: FeedTab;
  onChange: (tab: FeedTab) => void;
};

export function FeedTabs({ value, onChange }: Props) {
  return (
    <styled.div
      role="tablist"
      display="flex"
      width="full"
      style={{ borderBottom: "1px solid #e5e5e5" }}
    >
      {TABS.map((tab) => {
        const selected = tab.value === value;
        return (
          <styled.button
            key={tab.value}
            type="button"
            role="tab"
            aria-selected={selected}
            onClick={() => onChange(tab.value)}
            flex="1"
            cursor="pointer"
            style={{
              padding: "12px 0",
              fontSize: "13px",
              fontWeight: 500,
              letterSpacing: "0.04em",
              color: selected ? "#2c2c2a" : "#8a8a88",
              background: "transparent",
              border: "none",
              borderBottom: selected ? "2px solid #2c2c2a" : "2px solid transparent",
              marginBottom: "-1px",
            }}
          >
            {tab.label}
          </styled.button>
        );
      })}
    </styled.div>
  );
}
