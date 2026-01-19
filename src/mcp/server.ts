/**
 * MCP Server for TrainingPeaks
 */

import { Server } from "@modelcontextprotocol/sdk/server/index.js";
import {
  ListToolsRequestSchema,
  CallToolRequestSchema,
  type CallToolResult,
} from "@modelcontextprotocol/sdk/types.js";
import type { TrainingPeaksClient } from "../index";

import { userTools, getUser, getAthleteId } from "./tools/user";
import { workoutTools, getWorkouts, getWorkout, getWorkoutDetails } from "./tools/workouts";
import { filesTools, downloadFitFile, downloadAttachment, parseFitFile } from "./tools/files";
import { fitnessTools, getFitnessData, getCurrentFitness } from "./tools/fitness";
import {
  peaksTools,
  getPeaks,
  getAllPeaks,
  getWorkoutPeaks,
  getPowerPeaks,
  getRunningPeaks,
} from "./tools/peaks";
import { equipmentTools, getEquipment, getActiveEquipment } from "./tools/equipment";
import { eventsTools, getEvents } from "./tools/events";
import { settingsTools, getAthleteSettings, getTrainingZones } from "./tools/settings";
import {
  calendarTools,
  getAvailability,
  getCalendarNotes,
  getWorkoutTypes,
} from "./tools/calendar";

// Simple inline logger
function log(direction: "→" | "←", method: string, durationMs?: number) {
  const ts = new Date().toISOString().slice(11, 19);
  const dur = durationMs !== undefined ? ` (${durationMs}ms)` : "";
  console.log(`[${ts}] ${direction} ${method}${dur}`);
}

export function createMcpServer(client: TrainingPeaksClient): Server {
  const server = new Server(
    { name: "trainingpeaks-mcp", version: "0.1.0" },
    { capabilities: { tools: {} } },
  );

  // All tool definitions
  const allTools = [
    ...userTools,
    ...workoutTools,
    ...filesTools,
    ...fitnessTools,
    ...peaksTools,
    ...equipmentTools,
    ...eventsTools,
    ...settingsTools,
    ...calendarTools,
  ];

  // Tool handler registry - makes adding new tools a one-liner
  const toolHandlers: Record<string, (args: unknown) => Promise<string>> = {
    // User tools
    get_user: () => getUser(client),
    get_athlete_id: () => getAthleteId(client),
    // Workout tools
    get_workouts: (args) =>
      getWorkouts(
        client,
        args as { startDate: string; endDate: string; includeDeleted?: boolean },
      ),
    get_workout: (args) => getWorkout(client, args as { workoutId: number }),
    get_workout_details: (args) => getWorkoutDetails(client, args as { workoutId: number }),
    // File tools
    download_fit_file: (args) => downloadFitFile(client, args as { workoutId: number }),
    download_attachment: (args) =>
      downloadAttachment(client, args as { workoutId: number; attachmentId: number }),
    parse_fit_file: (args) => parseFitFile(args as { filePath: string }),
    // Fitness tools
    get_fitness_data: (args) =>
      getFitnessData(client, args as { startDate: string; endDate: string }),
    get_current_fitness: () => getCurrentFitness(client),
    // Peaks tools
    get_peaks: (args) =>
      getPeaks(
        client,
        args as {
          sport: string;
          type: string;
          startDate?: string;
          endDate?: string;
          limit?: number;
        },
      ),
    get_all_peaks: (args) =>
      getAllPeaks(
        client,
        args as { sport: string; startDate?: string; endDate?: string; limit?: number },
      ),
    get_workout_peaks: (args) => getWorkoutPeaks(client, args as { workoutId: number }),
    get_power_peaks: (args) =>
      getPowerPeaks(client, args as { startDate?: string; endDate?: string; limit?: number }),
    get_running_peaks: (args) =>
      getRunningPeaks(client, args as { startDate?: string; endDate?: string; limit?: number }),
    // Equipment tools
    get_equipment: () => getEquipment(client),
    get_active_equipment: () => getActiveEquipment(client),
    // Events tools
    get_events: (args) => getEvents(client, args as { startDate: string; endDate: string }),
    // Settings tools
    get_athlete_settings: () => getAthleteSettings(client),
    get_training_zones: () => getTrainingZones(client),
    // Calendar tools
    get_availability: (args) =>
      getAvailability(client, args as { startDate: string; endDate: string }),
    get_calendar_notes: (args) =>
      getCalendarNotes(client, args as { startDate: string; endDate: string }),
    get_workout_types: () => getWorkoutTypes(client),
  };

  // List all available tools
  server.setRequestHandler(ListToolsRequestSchema, async () => {
    log("→", "tools/list");
    log("←", `tools/list (${allTools.length} tools)`);
    return { tools: allTools };
  });

  // Handle tool calls
  server.setRequestHandler(CallToolRequestSchema, async (request): Promise<CallToolResult> => {
    const { name, arguments: args } = request.params;
    const start = Date.now();
    log("→", `tools/call ${name}`);

    try {
      const handler = toolHandlers[name];
      if (!handler) {
        throw new Error(`Unknown tool: ${name}`);
      }

      const result = await handler(args);
      log("←", `tools/call ${name}`, Date.now() - start);
      return { content: [{ type: "text", text: result }] };
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      log("←", `tools/call ${name} ERROR: ${message}`, Date.now() - start);
      return { content: [{ type: "text", text: `Error: ${message}` }], isError: true };
    }
  });

  return server;
}
