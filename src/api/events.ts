/**
 * Events API - Races and goal events
 */

import type { HttpClient } from "../client";
import type { UserApi } from "./user";
import type { RaceEvent } from "../types";

export class EventsApi {
  private client: HttpClient;
  private userApi: UserApi;

  constructor(client: HttpClient, userApi: UserApi) {
    this.client = client;
    this.userApi = userApi;
  }

  async getEvents(startDate: string, endDate: string): Promise<RaceEvent[]> {
    const athleteId = await this.userApi.getAthleteId();
    const endpoint = `/fitness/v6/athletes/${athleteId}/events/${startDate}/${endDate}`;
    return this.client.request<RaceEvent[]>(endpoint);
  }
}

export function createEventsApi(client: HttpClient, userApi: UserApi): EventsApi {
  return new EventsApi(client, userApi);
}
