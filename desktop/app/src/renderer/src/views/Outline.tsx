import type { Heading } from "@/lib/markdown";
import { cn } from "@/lib/utils";

/** Outline lists the headings of the shown document, indented by level; the heading in view is highlighted. */
export function Outline({ headings, active, onSelect }: { headings: Heading[]; active: string; onSelect: (id: string) => void }) {
  const top = Math.min(...headings.map((h) => h.level));
  return (
    <nav aria-label="Outline">
      <ul>
        {headings.map((h, i) => (
          <li key={i} className="my-0.5" style={{ paddingLeft: (h.level - top) * 12 }}>
            <a
              href={`#${h.id}`}
              className={cn(
                "block truncate rounded-sm px-2 py-0.5 text-muted-foreground no-underline hover:text-foreground",
                h.id === active && "active bg-primary/12 font-semibold text-primary hover:text-primary",
              )}
              aria-current={h.id === active ? "location" : undefined}
              onClick={(e) => {
                e.preventDefault();
                onSelect(h.id);
              }}
            >
              {h.text}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
}
