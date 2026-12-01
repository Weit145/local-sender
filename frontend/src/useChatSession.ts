import { useCallback, useEffect, useRef, useState } from "react";

/** UI state lives only as long as the current network generation. */
export function useChatSession(generation: number) {
  const [selectedID, setSelectedID] = useState("");
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [seen, setSeen] = useState<Record<string, number>>({});
  const positions = useRef<Record<string, { top: number; bottom: boolean }>>(
    {},
  );
  useEffect(() => {
    setSelectedID("");
    setDrafts({});
    setSeen({});
    positions.current = {};
  }, [generation]);
  const setDraft = useCallback((id: string, text: string) => {
    setDrafts((previous) => ({ ...previous, [id]: text }));
  }, []);
  const clearSent = useCallback((id: string, sent: string) => {
    setDrafts((previous) =>
      previous[id]?.trim() === sent ? { ...previous, [id]: "" } : previous,
    );
  }, []);
  const markSeen = useCallback((id: string, messageID: number) => {
    setSeen((previous) =>
      (previous[id] ?? 0) >= messageID
        ? previous
        : { ...previous, [id]: messageID },
    );
  }, []);
  return {
    selectedID,
    setSelectedID,
    drafts,
    setDraft,
    clearSent,
    seen,
    markSeen,
    positions,
  };
}
