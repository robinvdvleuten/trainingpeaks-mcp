/**
 * Fitness-related MCP tools
 */

import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const fitnessTools = [
  {
    name: "get_fitness_data",
    description: "Get fitness metrics (CTL, ATL, TSB) for a date range",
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
    name: "get_current_fitness",
    description: "Get current fitness metrics (CTL, ATL, TSB) for today",
    inputSchema: {
      type: "object",
      properties: {},
      required: [],
    },
  },
] as const;

// Tool handlers
export async function getFitnessData(
  client: TrainingPeaksClient,
  args: { startDate: string; endDate: string },
): Promise<string> {
  const fitness = await client.getFitnessData(args.startDate, args.endDate);
  return JSON.stringify(fitness, null, 2);
}

export async function getCurrentFitness(client: TrainingPeaksClient): Promise<string> {
  const fitness = await client.getCurrentFitness();
  return JSON.stringify(fitness, null, 2);
}
