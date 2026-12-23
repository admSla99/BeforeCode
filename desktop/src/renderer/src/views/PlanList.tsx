import { Badge } from "@/components/ui/badge";
import type { Plan } from "@shared/types";

const colors: Record<string, "success" | "primary" | "warning" | "muted"> = {
  approved: "success",
  done: "success",
  "in-review": "primary",
  "in-progress": "warning",
  closed: "muted",
};

const cell = "border-b px-2.5 py-2 text-left";

/** PlanList lists the plans in the order bfc list --json gives them, newest activity first. */
export function PlanList({ plans, onOpen = () => {} }: { plans: Plan[]; onOpen?: (id: string) => void }) {
  if (plans.length === 0) {
    return (
      <p className="text-muted-foreground">
        This repository has no plans yet. Create one with <code className="mono">bfc new</code> or in the TUI.
      </p>
    );
  }
  return (
    <table className="w-full border-collapse bg-card">
      <thead>
        <tr>
          {["ID", "Title", "State", "Author"].map((name) => (
            <th key={name} className={`${cell} font-semibold text-muted-foreground`}>
              {name}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {plans.map((plan) => (
          <tr
            key={plan.short_id}
            tabIndex={0}
            className="cursor-pointer outline-none hover:bg-accent focus:bg-accent"
            onClick={() => onOpen(plan.short_id)}
            onKeyDown={(e) => e.key === "Enter" && onOpen(plan.short_id)}
          >
            <td className={`${cell} mono`}>{plan.short_id}</td>
            <td className={cell}>{plan.title}</td>
            <td className={cell}>
              <Badge variant={colors[plan.state]}>{plan.state}</Badge>
            </td>
            <td className={cell}>{plan.author.name || plan.author.email}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
