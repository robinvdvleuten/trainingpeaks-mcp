/**
 * Calendar API - Availability, notes, and workout types
 */

import type { HttpClient } from "../client";
import type { UserApi } from "./user";
import type { Availability, CalendarNote, WorkoutType } from "../types";

export class CalendarApi {
  private client: HttpClient;
  private userApi: UserApi;

  constructor(client: HttpClient, userApi: UserApi) {
    this.client = client;
    this.userApi = userApi;
  }

  async getAvailability(startDate: string, endDate: string): Promise<Availability[]> {
    const athleteId = await this.userApi.getAthleteId();
    const endpoint = `/fitness/v1/athletes/${athleteId}/availability/${startDate}/${endDate}`;
    return this.client.request<Availability[]>(endpoint);
  }

  async getCalendarNotes(startDate: string, endDate: string): Promise<CalendarNote[]> {
    const athleteId = await this.userApi.getAthleteId();
    const endpoint = `/fitness/v1/athletes/${athleteId}/calendarNote/${startDate}/${endDate}`;
    return this.client.request<CalendarNote[]>(endpoint);
  }

  async getWorkoutTypes(): Promise<WorkoutType[]> {
    const endpoint = `/fitness/v6/workouttypes`;
    return this.client.request<WorkoutType[]>(endpoint);
  }
}

export function createCalendarApi(client: HttpClient, userApi: UserApi): CalendarApi {
  return new CalendarApi(client, userApi);
}
