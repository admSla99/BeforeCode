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
                "block truncate rounded-md px-2 py-0.5 text-muted-foreground no-underline hover:text-foreground",
                h.id === active && "active bg-accent font-medium text-foreground",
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
