/**
 * Equipment API - Gear tracking (shoes, bikes, etc.)
 */

import type { HttpClient } from "../client";
import type { UserApi } from "./user";
import type { Equipment } from "../types";

export class EquipmentApi {
  private client: HttpClient;
  private userApi: UserApi;

  constructor(client: HttpClient, userApi: UserApi) {
    this.client = client;
    this.userApi = userApi;
  }

  async getEquipment(): Promise<Equipment[]> {
    const athleteId = await this.userApi.getAthleteId();
    const endpoint = `/fitness/v1/athletes/${athleteId}/equipment`;
    return this.client.request<Equipment[]>(endpoint);
  }

  async getActiveEquipment(): Promise<Equipment[]> {
    const equipment = await this.getEquipment();
    return equipment.filter((e) => !e.retired);
  }
}

export function createEquipmentApi(client: HttpClient, userApi: UserApi): EquipmentApi {
  return new EquipmentApi(client, userApi);
}
