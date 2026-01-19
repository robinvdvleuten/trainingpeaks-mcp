/**
 * User-related MCP tools
 */

import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const userTools = [
  {
    name: "get_user",
    description: "Get the current user profile including athlete ID",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
  {
    name: "get_athlete_id",
    description: "Get just the athlete ID for the current user",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
] as const;

// Tool handlers
export async function getUser(client: TrainingPeaksClient): Promise<string> {
  const user = await client.getUser();
  return JSON.stringify(user, null, 2);
}

export async function getAthleteId(client: TrainingPeaksClient): Promise<string> {
  const athleteId = await client.getAthleteId();
  return JSON.stringify({ athleteId }, null, 2);
}
