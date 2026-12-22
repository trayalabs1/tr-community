"use client";

import { useEffect, useState } from "react";

import { styled } from "@/styled-system/jsx";
import { buildLearningURL, readTrayaToken } from "@/lib/learning/token";

export function LearningFrame() {
  const [src, setSrc] = useState<string | null | undefined>(undefined);

  useEffect(() => {
    console.log("[learning] NEXT_PUBLIC_LEARNING_URL =", process.env["NEXT_PUBLIC_LEARNING_URL"]);
    setSrc(buildLearningURL(readTrayaToken()));
  }, []);

  if (src === undefined) return null;

  if (src === null) {
    return (
      <styled.div p="8" textAlign="center" color="fg.muted" width="full">
        Explore is not available right now.
      </styled.div>
    );
  }

  return (
    <styled.iframe
      src={src}
      title="Explore"
      allow="autoplay; fullscreen; clipboard-write"
      style={{
        display: "block",
        width: "100%",
        maxWidth: "100%",
        border: "0",
        height: "calc(100dvh - 112px)",
        minHeight: "480px",
      }}
    />
  );
}
