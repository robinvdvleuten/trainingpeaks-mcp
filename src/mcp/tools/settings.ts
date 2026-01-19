/**
 * Settings-related MCP tools
 */

import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const settingsTools = [
  {
    name: "get_athlete_settings",
    description: "Get athlete settings including profile info and training zones",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
  {
    name: "get_training_zones",
    description:
      "Get training zones (heart rate, power, and speed/pace zones) for the athlete",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
] as const;

// Tool handlers
export async function getAthleteSettings(client: TrainingPeaksClient): Promise<string> {
  const settings = await client.getAthleteSettings();
  return JSON.stringify(settings, null, 2);
}

export async function getTrainingZones(client: TrainingPeaksClient): Promise<string> {
  const zones = await client.getTrainingZones();
  return JSON.stringify(zones, null, 2);
}
