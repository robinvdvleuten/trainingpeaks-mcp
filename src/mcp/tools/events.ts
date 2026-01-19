/**
 * Events-related MCP tools
 */

import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const eventsTools = [
  {
    name: "get_events",
    description:
      "Get races and events for a date range. Includes A/B/C priority races with goals and targets.",
    inputSchema: {
      type: "object",
      properties: {
        startDate: { type: "string", description: "Start date in YYYY-MM-DD format" },
        endDate: { type: "string", description: "End date in YYYY-MM-DD format" },
      },
      required: ["startDate", "endDate"],
    },
  },
] as const;

// Tool handlers
export async function getEvents(
  client: TrainingPeaksClient,
  args: { startDate: string; endDate: string },
): Promise<string> {
  const events = await client.getEvents(args.startDate, args.endDate);
  return JSON.stringify(events, null, 2);
}
