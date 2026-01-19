/**
 * Equipment-related MCP tools
 */

import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const equipmentTools = [
  {
    name: "get_equipment",
    description:
      "Get all equipment (shoes, bikes, etc.) with distance tracking. Includes both active and retired gear.",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
  {
    name: "get_active_equipment",
    description: "Get only active (non-retired) equipment",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
] as const;

// Tool handlers
export async function getEquipment(client: TrainingPeaksClient): Promise<string> {
  const equipment = await client.getEquipment();
  return JSON.stringify(equipment, null, 2);
}

export async function getActiveEquipment(client: TrainingPeaksClient): Promise<string> {
  const equipment = await client.getActiveEquipment();
  return JSON.stringify(equipment, null, 2);
}
