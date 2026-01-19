/**
 * TrainingPeaks MCP Server
 *
 * Usage:
 *   TP_USERNAME=your-username TP_PASSWORD=your-password bun run start
 */

import express from "express";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import { AuthManager, createAuthManager } from "./auth";
import { HttpClient, createHttpClient, HttpError } from "./client";
import { UserApi, createUserApi } from "./api/user";
import { WorkoutsApi, createWorkoutsApi } from "./api/workouts";
import { FilesApi, createFilesApi } from "./api/files";
import { FitnessApi, createFitnessApi } from "./api/fitness";
import { PeaksApi, createPeaksApi } from "./api/peaks";
import { EquipmentApi, createEquipmentApi } from "./api/equipment";
import { EventsApi, createEventsApi } from "./api/events";
import { SettingsApi, createSettingsApi } from "./api/settings";
import { CalendarApi, createCalendarApi } from "./api/calendar";
import { createMcpServer } from "./mcp/server";
import type {
  ClientOptions,
  User,
  WorkoutSummary,
  WorkoutDetail,
  FitnessMetrics,
  PeakSport,
  PeakType,
  PeakData,
  PeaksResponse,
  WorkoutPeaks,
  GetWorkoutsOptions,
  GetPeaksOptions,
  AuthToken,
  Equipment,
  RaceEvent,
  AthleteSettings,
  HeartRateZone,
  PowerZone,
  SpeedZone,
  Availability,
  CalendarNote,
  WorkoutType,
} from "./types";

const TOKEN_FILE = "./tokens.json";

export class TrainingPeaksClient {
  private authManager: AuthManager;
  private httpClient: HttpClient;
  private userApi: UserApi;
  private workoutsApi: WorkoutsApi;
  private filesApi: FilesApi;
  private fitnessApi: FitnessApi;
  private peaksApi: PeaksApi;
  private equipmentApi: EquipmentApi;
  private eventsApi: EventsApi;
  private settingsApi: SettingsApi;
  private calendarApi: CalendarApi;

  constructor(options: ClientOptions = {}) {
    const username = options.username || process.env.TP_USERNAME;
    const password = options.password || process.env.TP_PASSWORD;

    if (!username || !password) {
      throw new Error(
        "TrainingPeaks credentials required. " +
          "Provide username/password in options or set TP_USERNAME/TP_PASSWORD env vars.",
      );
    }

    this.authManager = createAuthManager({ username, password }, options.headless ?? true);
    this.httpClient = createHttpClient(this.authManager);
    this.userApi = createUserApi(this.httpClient);
    this.workoutsApi = createWorkoutsApi(this.httpClient, this.userApi);
    this.filesApi = createFilesApi(this.httpClient, this.userApi);
    this.fitnessApi = createFitnessApi(this.httpClient, this.userApi);
    this.peaksApi = createPeaksApi(this.httpClient, this.userApi);
    this.equipmentApi = createEquipmentApi(this.httpClient, this.userApi);
    this.eventsApi = createEventsApi(this.httpClient, this.userApi);
    this.settingsApi = createSettingsApi(this.httpClient, this.userApi);
    this.calendarApi = createCalendarApi(this.httpClient, this.userApi);
  }

  // Load cached token
  async loadCachedToken(): Promise<boolean> {
    try {
      const file = Bun.file(TOKEN_FILE);
      if (await file.exists()) {
        const data = (await file.json()) as AuthToken;
        if (data.token && data.athleteId) {
          data.expiresAt = data.expiresAt ? new Date(data.expiresAt) : undefined;
          this.authManager.setAuthToken(data);
          console.log("Loaded cached token");
          return true;
        }
      }
    } catch {
      // File doesn't exist or is invalid
    }
    return false;
  }

  // Save token to cache
  async saveCachedToken(): Promise<void> {
    const token = this.authManager.getAuthToken();
    if (token) {
      await Bun.write(TOKEN_FILE, JSON.stringify(token, null, 2));
      console.log("Token saved to cache");
    }
  }

  // User methods
  async getUser(): Promise<User> {
    return this.userApi.getUser();
  }

  async getAthleteId(): Promise<number> {
    return this.userApi.getAthleteId();
  }

  // Workout methods
  async getWorkouts(
    startDate: string,
    endDate: string,
    options?: GetWorkoutsOptions,
  ): Promise<WorkoutSummary[]> {
    return this.workoutsApi.getWorkouts(startDate, endDate, options);
  }

  async getCurrentWeekWorkouts(options?: GetWorkoutsOptions): Promise<WorkoutSummary[]> {
    return this.workoutsApi.getCurrentWeekWorkouts(options);
  }

  async getWorkout(workoutId: number): Promise<WorkoutSummary> {
    return this.workoutsApi.getWorkout(workoutId);
  }

  async getWorkoutDetails(workoutId: number): Promise<WorkoutDetail> {
    return this.workoutsApi.getWorkoutDetails(workoutId);
  }

  // File methods
  async downloadFitFile(workoutId: number): Promise<Buffer> {
    return this.filesApi.downloadFitFile(workoutId);
  }

  async downloadAttachment(workoutId: number, attachmentId: number): Promise<Buffer> {
    return this.filesApi.downloadAttachment(workoutId, attachmentId);
  }

  // Fitness methods
  async getFitnessData(startDate: string, endDate: string): Promise<FitnessMetrics[]> {
    return this.fitnessApi.getFitnessData(startDate, endDate);
  }

  async getCurrentFitness(): Promise<FitnessMetrics> {
    return this.fitnessApi.getCurrentFitness();
  }

  // Peaks methods
  async getPeaks(
    sport: PeakSport,
    type: PeakType,
    options?: GetPeaksOptions,
  ): Promise<PeaksResponse> {
    return this.peaksApi.getPeaks(sport, type, options);
  }

  async getAllPeaks(sport: PeakSport, options?: GetPeaksOptions): Promise<PeaksResponse> {
    return this.peaksApi.getAllPeaks(sport, options);
  }

  async getWorkoutPeaks(workoutId: number): Promise<WorkoutPeaks> {
    return this.peaksApi.getWorkoutPeaks(workoutId);
  }

  async getPowerPeaks(options?: GetPeaksOptions): Promise<PeakData[]> {
    return this.peaksApi.getPowerPeaks(options);
  }

  async getRunningPeaks(options?: GetPeaksOptions): Promise<PeakData[]> {
    return this.peaksApi.getRunningPeaks(options);
  }

  // Equipment methods
  async getEquipment(): Promise<Equipment[]> {
    return this.equipmentApi.getEquipment();
  }

  async getActiveEquipment(): Promise<Equipment[]> {
    return this.equipmentApi.getActiveEquipment();
  }

  // Events methods
  async getEvents(startDate: string, endDate: string): Promise<RaceEvent[]> {
    return this.eventsApi.getEvents(startDate, endDate);
  }

  // Settings methods
  async getAthleteSettings(): Promise<AthleteSettings> {
    return this.settingsApi.getSettings();
  }

  async getTrainingZones(): Promise<{
    heartRate: HeartRateZone[];
    power: PowerZone[];
    speed: SpeedZone[];
  }> {
    return this.settingsApi.getTrainingZones();
  }

  // Calendar methods
  async getAvailability(startDate: string, endDate: string): Promise<Availability[]> {
    return this.calendarApi.getAvailability(startDate, endDate);
  }

  async getCalendarNotes(startDate: string, endDate: string): Promise<CalendarNote[]> {
    return this.calendarApi.getCalendarNotes(startDate, endDate);
  }

  async getWorkoutTypes(): Promise<WorkoutType[]> {
    return this.calendarApi.getWorkoutTypes();
  }

  // Ensure authenticated (call at startup to avoid slow first request)
  async ensureAuthenticated(): Promise<void> {
    // getToken() returns null if no token or if expired
    const token = this.authManager.getToken();
    if (token) {
      console.log("Using cached authentication token");
      return;
    }

    console.log("Authenticating with TrainingPeaks...");
    const startTime = Date.now();
    await this.authManager.authenticate();
    await this.saveCachedToken();
    const duration = ((Date.now() - startTime) / 1000).toFixed(1);
    console.log(`Authentication complete (${duration}s)`);
  }

  // Cleanup
  async close(): Promise<void> {
    await this.authManager.close();
  }
}

export function createClient(options?: ClientOptions): TrainingPeaksClient {
  return new TrainingPeaksClient(options);
}

// Export types
export type {
  ClientOptions,
  User,
  WorkoutSummary,
  WorkoutDetail,
  FitnessMetrics,
  PeakSport,
  PeakType,
  PeakData,
  PeaksResponse,
  WorkoutPeaks,
  GetWorkoutsOptions,
  GetPeaksOptions,
  AuthToken,
  Equipment,
  RaceEvent,
  AthleteSettings,
  HeartRateZone,
  PowerZone,
  SpeedZone,
  Availability,
  CalendarNote,
  WorkoutType,
};
export { HttpError };

// ============================================================================
// MCP HTTP Server
// ============================================================================

async function main() {
  const app = express();
  app.use(express.json());

  // Create TrainingPeaks client
  const client = new TrainingPeaksClient({ headless: true });

  // Try to load cached token, then ensure we're authenticated
  await client.loadCachedToken();
  await client.ensureAuthenticated();

  // Create MCP server
  const mcpServer = createMcpServer(client);

  // MCP endpoint - stateless mode
  app.post("/mcp", async (req, res) => {
    const transport = new StreamableHTTPServerTransport({
      sessionIdGenerator: undefined, // Stateless
    });

    res.on("close", () => transport.close());
    await mcpServer.connect(transport);
    await transport.handleRequest(req, res, req.body);
  });

  // Handle cleanup on exit
  process.on("SIGINT", async () => {
    await client.close();
    process.exit(0);
  });

  process.on("SIGTERM", async () => {
    await client.close();
    process.exit(0);
  });

  const PORT = process.env.PORT || 3000;
  app.listen(PORT, () => {
    console.log(`TrainingPeaks MCP server running on http://localhost:${PORT}/mcp`);
  });
}

main().catch((error) => {
  console.error("Failed to start MCP server:", error);
  process.exit(1);
});
