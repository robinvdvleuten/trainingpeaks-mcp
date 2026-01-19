/**
 * Peaks-related MCP tools (personal records)
 */

import type { TrainingPeaksClient } from "../../index";
import type { PeakSport, PeakType } from "../../types";

// Tool definitions (plain JSON Schema)
export const peaksTools = [
  {
    name: "get_peaks",
    description: "Get peaks/personal records for a specific sport and type",
    inputSchema: {
      type: "object",
      properties: {
        sport: { type: "string", enum: ["Bike", "Run"], description: "Sport type" },
        type: { type: "string", description: "Peak type (e.g., power5min, speed5K)" },
        startDate: { type: "string", description: "Start date filter (YYYY-MM-DD)" },
        endDate: { type: "string", description: "End date filter (YYYY-MM-DD)" },
        limit: { type: "number", description: "Maximum number of results" },
      },
      required: ["sport", "type"],
    },
  },
  {
    name: "get_all_peaks",
    description: "Get all peaks/personal records for a sport",
    inputSchema: {
      type: "object",
      properties: {
        sport: { type: "string", enum: ["Bike", "Run"], description: "Sport type" },
        startDate: { type: "string", description: "Start date filter (YYYY-MM-DD)" },
        endDate: { type: "string", description: "End date filter (YYYY-MM-DD)" },
        limit: { type: "number", description: "Maximum number of results" },
      },
      required: ["sport"],
    },
  },
  {
    name: "get_workout_peaks",
    description: "Get peaks/PRs achieved in a specific workout",
    inputSchema: {
      type: "object",
      properties: {
        workoutId: { type: "number", description: "The workout ID" },
      },
      required: ["workoutId"],
    },
  },
  {
    name: "get_power_peaks",
    description: "Get cycling power peaks (convenience method for bike power PRs)",
    inputSchema: {
      type: "object",
      properties: {
        startDate: { type: "string", description: "Start date filter (YYYY-MM-DD)" },
        endDate: { type: "string", description: "End date filter (YYYY-MM-DD)" },
        limit: { type: "number", description: "Maximum number of results" },
      },
      required: [],
    },
  },
  {
    name: "get_running_peaks",
    description: "Get running pace peaks (convenience method for running PRs)",
    inputSchema: {
      type: "object",
      properties: {
        startDate: { type: "string", description: "Start date filter (YYYY-MM-DD)" },
        endDate: { type: "string", description: "End date filter (YYYY-MM-DD)" },
        limit: { type: "number", description: "Maximum number of results" },
      },
      required: [],
    },
  },
] as const;

// Tool handlers
export async function getPeaks(
  client: TrainingPeaksClient,
  args: { sport: string; type: string; startDate?: string; endDate?: string; limit?: number },
): Promise<string> {
  const peaks = await client.getPeaks(args.sport as PeakSport, args.type as PeakType, {
    startDate: args.startDate,
    endDate: args.endDate,
    limit: args.limit,
  });
  return JSON.stringify(peaks, null, 2);
}

export async function getAllPeaks(
  client: TrainingPeaksClient,
  args: { sport: string; startDate?: string; endDate?: string; limit?: number },
): Promise<string> {
  const peaks = await client.getAllPeaks(args.sport as PeakSport, {
    startDate: args.startDate,
    endDate: args.endDate,
    limit: args.limit,
  });
  return JSON.stringify(peaks, null, 2);
}

export async function getWorkoutPeaks(
  client: TrainingPeaksClient,
  args: { workoutId: number },
): Promise<string> {
  const peaks = await client.getWorkoutPeaks(args.workoutId);
  return JSON.stringify(peaks, null, 2);
}

export async function getPowerPeaks(
  client: TrainingPeaksClient,
  args: { startDate?: string; endDate?: string; limit?: number },
): Promise<string> {
  const peaks = await client.getPowerPeaks({
    startDate: args.startDate,
    endDate: args.endDate,
    limit: args.limit,
  });
  return JSON.stringify(peaks, null, 2);
}

export async function getRunningPeaks(
  client: TrainingPeaksClient,
  args: { startDate?: string; endDate?: string; limit?: number },
): Promise<string> {
  const peaks = await client.getRunningPeaks({
    startDate: args.startDate,
    endDate: args.endDate,
    limit: args.limit,
  });
  return JSON.stringify(peaks, null, 2);
}
