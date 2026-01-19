/**
 * Settings API - Athlete settings, zones, and thresholds
 */

import type { HttpClient } from "../client";
import type { UserApi } from "./user";
import type { AthleteSettings, HeartRateZone, PowerZone, SpeedZone } from "../types";

interface RawSettings {
  athleteId: number;
  userName: string;
  email: string;
  firstName: string;
  lastName: string;
  gender?: string;
  birthday?: string;
  age?: number;
  units: number;
  timeZone: string;
  heartRateZones: HeartRateZone[];
  powerZones: PowerZone[];
  speedZones: SpeedZone[];
}

export class SettingsApi {
  private client: HttpClient;
  private userApi: UserApi;

  constructor(client: HttpClient, userApi: UserApi) {
    this.client = client;
    this.userApi = userApi;
  }

  async getSettings(): Promise<AthleteSettings> {
    const athleteId = await this.userApi.getAthleteId();
    const endpoint = `/fitness/v1/athletes/${athleteId}/settings`;
    const raw = await this.client.request<RawSettings>(endpoint);

    return {
      athleteId: raw.athleteId,
      userName: raw.userName,
      email: raw.email,
      firstName: raw.firstName,
      lastName: raw.lastName,
      gender: raw.gender,
      birthday: raw.birthday,
      age: raw.age,
      units: raw.units,
      timeZone: raw.timeZone,
      heartRateZones: raw.heartRateZones,
      powerZones: raw.powerZones,
      speedZones: raw.speedZones,
    };
  }

  async getTrainingZones(): Promise<{
    heartRate: HeartRateZone[];
    power: PowerZone[];
    speed: SpeedZone[];
  }> {
    const settings = await this.getSettings();
    return {
      heartRate: settings.heartRateZones,
      power: settings.powerZones,
      speed: settings.speedZones,
    };
  }
}

export function createSettingsApi(client: HttpClient, userApi: UserApi): SettingsApi {
  return new SettingsApi(client, userApi);
}
