/**
 * Workouts API
 */

import type { HttpClient } from "../client";
import type { UserApi } from "./user";
import type { WorkoutSummary, WorkoutDetail, GetWorkoutsOptions } from "../types";

const MAX_DATE_RANGE_DAYS = 90;

export class WorkoutsApi {
  private client: HttpClient;
  private userApi: UserApi;

  constructor(client: HttpClient, userApi: UserApi) {
    this.client = client;
    this.userApi = userApi;
  }

  async getWorkouts(
    startDate: string,
    endDate: string,
    options: GetWorkoutsOptions = {},
  ): Promise<WorkoutSummary[]> {
    const athleteId = await this.userApi.getAthleteId();
    const dateRanges = this.chunkDateRange(startDate, endDate, MAX_DATE_RANGE_DAYS);

    const allWorkouts: WorkoutSummary[] = [];

    for (const range of dateRanges) {
      const workouts = await this.fetchWorkoutsForRange(athleteId, range.start, range.end, options);
      allWorkouts.push(...workouts);
    }

    return allWorkouts;
  }

  async getCurrentWeekWorkouts(options: GetWorkoutsOptions = {}): Promise<WorkoutSummary[]> {
    const { start, end } = this.getCurrentWeekRange();
    return this.getWorkouts(start, end, options);
  }

  private async fetchWorkoutsForRange(
    athleteId: number,
    startDate: string,
    endDate: string,
    options: GetWorkoutsOptions,
  ): Promise<WorkoutSummary[]> {
    const endpoint = `/fitness/v6/athletes/${athleteId}/workouts/${startDate}/${endDate}`;
    const response = await this.client.request<WorkoutApiResponse[]>(endpoint);

    return response
      .filter((w) => options.includeDeleted || !w.isDeleted)
      .map((w) => this.mapWorkoutResponse(w));
  }

  async getWorkout(workoutId: number): Promise<WorkoutSummary> {
    const athleteId = await this.userApi.getAthleteId();
    const endpoint = `/fitness/v6/athletes/${athleteId}/workouts/${workoutId}`;
    const response = await this.client.request<WorkoutApiResponse>(endpoint);
    return this.mapWorkoutResponse(response);
  }

  async getWorkoutDetails(workoutId: number): Promise<WorkoutDetail> {
    const athleteId = await this.userApi.getAthleteId();
    const endpoint = `/fitness/v6/athletes/${athleteId}/workouts/${workoutId}`;
    const response = await this.client.request<WorkoutApiResponse>(endpoint);
    return this.mapWorkoutDetailResponse(response);
  }

  private mapWorkoutResponse(w: WorkoutApiResponse): WorkoutSummary {
    const hasDeviceData = !!(w.heartRateAverage || w.powerAverage || w.startTime);

    return {
      workoutId: w.workoutId,
      athleteId: w.athleteId,
      title: w.title,
      workoutDay: w.workoutDay,
      workoutType:
        w.userTags?.split(",")[0] || w.workoutTypeValueId?.toString() || w.workoutType || "Unknown",
      completedDate: w.startTime,
      description: w.description,
      totalTimePlanned: w.totalTimePlanned,
      totalTime: w.totalTime,
      totalDistancePlanned: w.totalDistancePlanned,
      totalDistance: w.distance,
      tssPlanned: w.tssPlanned,
      tssActual: w.tssActual,
      ifPlanned: w.ifPlanned,
      ifActual: w.if,
      energyPlanned: w.energyPlanned,
      energy: w.energy,
      elevationGain: w.elevationGain,
      elevationLoss: w.elevationLoss,
      hasFile: hasDeviceData,
    };
  }

  private mapWorkoutDetailResponse(w: WorkoutApiResponse): WorkoutDetail {
    const summary = this.mapWorkoutResponse(w);
    const hasMetrics =
      w.heartRateAverage || w.powerAverage || w.cadenceAverage || w.velocityAverage;

    return {
      ...summary,
      metrics: hasMetrics
        ? {
            averageHeartRate: w.heartRateAverage,
            maxHeartRate: w.heartRateMaximum,
            averagePower: w.powerAverage,
            maxPower: w.powerMaximum,
            normalizedPower: w.normalizedPowerActual,
            averageCadence: w.cadenceAverage,
            maxCadence: w.cadenceMaximum,
            averageSpeed: w.velocityAverage,
            maxSpeed: w.velocityMaximum,
          }
        : undefined,
    };
  }

  private getCurrentWeekRange(): { start: string; end: string } {
    const now = new Date();
    const dayOfWeek = now.getDay();

    const start = new Date(now);
    const daysToMonday = dayOfWeek === 0 ? 6 : dayOfWeek - 1;
    start.setDate(now.getDate() - daysToMonday);

    const end = new Date(start);
    end.setDate(start.getDate() + 6);

    return {
      start: this.formatDate(start),
      end: this.formatDate(end),
    };
  }

  private chunkDateRange(
    startDate: string,
    endDate: string,
    maxDays: number,
  ): Array<{ start: string; end: string }> {
    const ranges: Array<{ start: string; end: string }> = [];
    const start = new Date(startDate);
    const end = new Date(endDate);

    let currentStart = new Date(start);

    while (currentStart < end) {
      const currentEnd = new Date(currentStart);
      currentEnd.setDate(currentEnd.getDate() + maxDays - 1);

      if (currentEnd > end) {
        currentEnd.setTime(end.getTime());
      }

      ranges.push({
        start: this.formatDate(currentStart),
        end: this.formatDate(currentEnd),
      });

      currentStart = new Date(currentEnd);
      currentStart.setDate(currentStart.getDate() + 1);
    }

    return ranges;
  }

  private formatDate(date: Date): string {
    return date.toISOString().split("T")[0] || "";
  }
}

// API response types
interface WorkoutApiResponse {
  workoutId: number;
  athleteId: number;
  title?: string;
  workoutDay: string;
  startTime?: string;
  workoutType?: string;
  workoutTypeValueId?: number;
  userTags?: string;
  description?: string;
  totalTimePlanned?: number;
  totalTime?: number;
  totalDistancePlanned?: number;
  distance?: number;
  tssPlanned?: number;
  tssActual?: number;
  ifPlanned?: number;
  if?: number;
  energyPlanned?: number;
  energy?: number;
  elevationGain?: number;
  elevationLoss?: number;
  heartRateAverage?: number;
  heartRateMaximum?: number;
  powerAverage?: number;
  powerMaximum?: number;
  normalizedPowerActual?: number;
  cadenceAverage?: number;
  cadenceMaximum?: number;
  velocityAverage?: number;
  velocityMaximum?: number;
  isDeleted?: boolean;
}

export function createWorkoutsApi(client: HttpClient, userApi: UserApi): WorkoutsApi {
  return new WorkoutsApi(client, userApi);
}
