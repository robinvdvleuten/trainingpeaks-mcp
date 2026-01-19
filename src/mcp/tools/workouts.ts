/**
 * Workout-related MCP tools
 */

import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const workoutTools = [
  {
    name: "get_workouts",
    description: "Get a list of workouts within a date range",
    inputSchema: {
      type: "object",
      properties: {
        startDate: { type: "string", description: "Start date in YYYY-MM-DD format" },
        endDate: { type: "string", description: "End date in YYYY-MM-DD format" },
        includeDeleted: { type: "boolean", description: "Include deleted workouts" },
      },
      required: ["startDate", "endDate"],
    },
  },
  {
    name: "get_workout",
    description: "Get a single workout summary by ID",
    inputSchema: {
      type: "object",
      properties: {
        workoutId: { type: "number", description: "The workout ID" },
      },
      required: ["workoutId"],
    },
  },
  {
    name: "get_workout_details",
    description: "Get detailed workout data including metrics",
    inputSchema: {
      type: "object",
      properties: {
        workoutId: { type: "number", description: "The workout ID" },
      },
      required: ["workoutId"],
    },
  },
] as const;

// Tool argument types
interface GetWorkoutsArgs {
  startDate: string;
  endDate: string;
  includeDeleted?: boolean;
}

interface GetWorkoutArgs {
  workoutId: number;
}

// Tool handlers
export async function getWorkouts(
  client: TrainingPeaksClient,
  args: GetWorkoutsArgs,
): Promise<string> {
  const workouts = await client.getWorkouts(args.startDate, args.endDate, {
    includeDeleted: args.includeDeleted,
  });
  return JSON.stringify(workouts, null, 2);
}

export async function getWorkout(
  client: TrainingPeaksClient,
  args: GetWorkoutArgs,
): Promise<string> {
  const workout = await client.getWorkout(args.workoutId);
  return JSON.stringify(workout, null, 2);
}

export async function getWorkoutDetails(
  client: TrainingPeaksClient,
  args: GetWorkoutArgs,
): Promise<string> {
  const workout = await client.getWorkoutDetails(args.workoutId);
  return JSON.stringify(workout, null, 2);
}
