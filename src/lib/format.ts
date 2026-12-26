import type { MatchGoal } from "../types";

function goalScorerSummary(goals?: MatchGoal[]) {
  return (goals ?? [])
    .map((goal) => {
      const name = goal.scorer?.name;
      if (!name) {
        return "";
      }
      const minute = goal.minute == null
        ? ""
        : ` (${goal.minute}${goal.injury_time ? `+${goal.injury_time}` : ""}′)`;
      const ownGoal = goal.type === "OWN_GOAL" ? " (c.s.c.)" : "";
      return `${name}${ownGoal}${minute}`;
    })
    .filter(Boolean)
    .join(" · ");
}

export { goalScorerSummary };
