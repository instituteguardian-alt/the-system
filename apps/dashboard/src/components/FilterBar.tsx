"use client";
import { useState } from "react";

export function FilterBar({ channels }: { channels: string[] }) {
  const [active, setActive] = useState<string>("");
  return (
    <div style={{ marginBottom: 12 }}>
      <button
        className="btn"
        style={{ marginRight: 8, background: active === "" ? undefined : "#232a38" }}
        onClick={() => setActive("")}
      >
        All
      </button>
      {channels.map((c) => (
        <button
          key={c}
          className="btn"
          style={{ marginRight: 8, background: active === c ? undefined : "#232a38" }}
          onClick={() => setActive(c)}
        >
          {c}
        </button>
      ))}
    </div>
  );
}
