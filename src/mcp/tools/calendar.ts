/**
 * Calendar-related MCP tools (availability, notes, workout types)
 */

import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const calendarTools = [
  {
    name: "get_availability",
    description:
      "Get athlete availability periods (limited availability days, time off, etc.) for a date range",
    inputSchema: {
      type: "object",
      properties: {
        startDate: { type: "string", description: "Start date in YYYY-MM-DD format" },
        endDate: { type: "string", description: "End date in YYYY-MM-DD format" },
      },
      required: ["startDate", "endDate"],
    },
  },
  {
    name: "get_calendar_notes",
    description: "Get calendar notes and announcements for a date range",
    inputSchema: {
      type: "object",
      properties: {
        startDate: { type: "string", description: "Start date in YYYY-MM-DD format" },
        endDate: { type: "string", description: "End date in YYYY-MM-DD format" },
      },
      required: ["startDate", "endDate"],
    },
  },
  {
    name: "get_workout_types",
    description: "Get the master list of workout types and subtypes (Swim, Bike, Run, etc.)",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
] as const;

// Tool handlers
export async function getAvailability(
  client: TrainingPeaksClient,
  args: { startDate: string; endDate: string },
): Promise<string> {
  const availability = await client.getAvailability(args.startDate, args.endDate);
  return JSON.stringify(availability, null, 2);
}

export async function getCalendarNotes(
  client: TrainingPeaksClient,
  args: { startDate: string; endDate: string },
): Promise<string> {
  const notes = await client.getCalendarNotes(args.startDate, args.endDate);
  return JSON.stringify(notes, null, 2);
}

export async function getWorkoutTypes(client: TrainingPeaksClient): Promise<string> {
  const types = await client.getWorkoutTypes();
  return JSON.stringify(types, null, 2);
}
