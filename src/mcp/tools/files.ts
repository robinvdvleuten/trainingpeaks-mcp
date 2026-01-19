/**
 * File-related MCP tools
 */

import * as fs from "node:fs/promises";
import * as os from "node:os";
import * as path from "node:path";
import type { TrainingPeaksClient } from "../../index";

// Tool definitions (plain JSON Schema)
export const filesTools = [
  {
    name: "download_fit_file",
    description: "Download the FIT file for a workout. Returns the file path where it was saved.",
    inputSchema: {
      type: "object",
      properties: {
        workoutId: { type: "number", description: "The workout ID" },
      },
      required: ["workoutId"],
    },
  },
  {
    name: "download_attachment",
    description: "Download a workout attachment. Returns the file path where it was saved.",
    inputSchema: {
      type: "object",
      properties: {
        workoutId: { type: "number", description: "The workout ID" },
        attachmentId: { type: "number", description: "The attachment ID" },
      },
      required: ["workoutId", "attachmentId"],
    },
  },
  {
    name: "parse_fit_file",
    description: "Parse a FIT file and extract structured data (sessions, laps, records)",
    inputSchema: {
      type: "object",
      properties: {
        filePath: { type: "string", description: "Path to the FIT file to parse" },
      },
      required: ["filePath"],
    },
  },
] as const;

// Tool handlers
export async function downloadFitFile(
  client: TrainingPeaksClient,
  args: { workoutId: number },
): Promise<string> {
  const buffer = await client.downloadFitFile(args.workoutId);
  const tempDir = os.tmpdir();
  const filePath = path.join(tempDir, `workout_${args.workoutId}.fit`);
  await fs.writeFile(filePath, buffer);
  return JSON.stringify(
    {
      success: true,
      filePath,
      size: buffer.length,
      message: `FIT file saved to ${filePath}. Use parse_fit_file to extract structured data.`,
    },
    null,
    2,
  );
}

export async function downloadAttachment(
  client: TrainingPeaksClient,
  args: { workoutId: number; attachmentId: number },
): Promise<string> {
  const buffer = await client.downloadAttachment(args.workoutId, args.attachmentId);
  const tempDir = os.tmpdir();
  const filePath = path.join(tempDir, `attachment_${args.workoutId}_${args.attachmentId}`);
  await fs.writeFile(filePath, buffer);
  return JSON.stringify(
    {
      success: true,
      filePath,
      size: buffer.length,
      message: `Attachment saved to ${filePath}`,
    },
    null,
    2,
  );
}

export async function parseFitFile(args: { filePath: string }): Promise<string> {
  // Dynamic import to handle the FIT SDK
  const { Decoder, Stream } = await import("@garmin/fitsdk");

  const buffer = await fs.readFile(args.filePath);
  const stream = Stream.fromBuffer(buffer);
  const decoder = new Decoder(stream);

  if (!decoder.isFIT()) {
    throw new Error("File is not a valid FIT file");
  }

  if (!decoder.checkIntegrity()) {
    throw new Error("FIT file integrity check failed");
  }

  const { messages } = decoder.read();

  // Extract key data from FIT file
  const result: Record<string, unknown> = {};

  const fileIdMesgs = messages.fileIdMesgs;
  if (fileIdMesgs && fileIdMesgs.length > 0) {
    result.fileId = fileIdMesgs[0];
  }

  const sessionMesgs = messages.sessionMesgs;
  if (sessionMesgs && sessionMesgs.length > 0) {
    result.sessions = sessionMesgs.map((session: Record<string, unknown>) => ({
      sport: session.sport,
      subSport: session.subSport,
      startTime: session.startTime,
      totalElapsedTime: session.totalElapsedTime,
      totalTimerTime: session.totalTimerTime,
      totalDistance: session.totalDistance,
      totalCalories: session.totalCalories,
      avgSpeed: session.avgSpeed,
      maxSpeed: session.maxSpeed,
      avgHeartRate: session.avgHeartRate,
      maxHeartRate: session.maxHeartRate,
      avgPower: session.avgPower,
      maxPower: session.maxPower,
      normalizedPower: session.normalizedPower,
      avgCadence: session.avgCadence,
      maxCadence: session.maxCadence,
      totalAscent: session.totalAscent,
      totalDescent: session.totalDescent,
    }));
  }

  const lapMesgs = messages.lapMesgs;
  if (lapMesgs && lapMesgs.length > 0) {
    result.laps = lapMesgs.map((lap: Record<string, unknown>) => ({
      startTime: lap.startTime,
      totalElapsedTime: lap.totalElapsedTime,
      totalDistance: lap.totalDistance,
      avgSpeed: lap.avgSpeed,
      maxSpeed: lap.maxSpeed,
      avgHeartRate: lap.avgHeartRate,
      maxHeartRate: lap.maxHeartRate,
      avgPower: lap.avgPower,
      maxPower: lap.maxPower,
      avgCadence: lap.avgCadence,
    }));
  }

  // Include record count but not full records (too verbose)
  const recordMesgs = messages.recordMesgs;
  if (recordMesgs && recordMesgs.length > 0) {
    result.recordCount = recordMesgs.length;
    result.recordSummary = {
      firstRecord: recordMesgs[0],
      lastRecord: recordMesgs[recordMesgs.length - 1],
    };
  }

  return JSON.stringify(result, null, 2);
}
