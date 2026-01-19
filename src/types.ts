// Authentication
export interface AuthCredentials {
  username: string;
  password: string;
}

export interface AuthToken {
  token: string;
  athleteId: number;
  expiresAt?: Date;
}

// User
export interface User {
  id: number;
  athleteId: number;
  email: string;
  firstName: string;
  lastName: string;
  dateOfBirth?: string;
  gender?: string;
  countryCode?: string;
  timezone?: string;
  isPremium?: boolean;
}

// Workout Summary
export interface WorkoutSummary {
  workoutId: number;
  athleteId: number;
  title?: string;
  workoutDay: string;
  workoutType: string;
  completedDate?: string;
  description?: string;
  totalTimePlanned?: number;
  totalTime?: number;
  totalDistancePlanned?: number;
  totalDistance?: number;
  tssPlanned?: number;
  tssActual?: number;
  ifPlanned?: number;
  ifActual?: number;
  energyPlanned?: number;
  energy?: number;
  elevationGain?: number;
  elevationLoss?: number;
  hasFile?: boolean;
}

// Workout Details
export interface WorkoutDetail extends WorkoutSummary {
  metrics?: WorkoutMetrics;
}

export interface WorkoutMetrics {
  averageHeartRate?: number;
  maxHeartRate?: number;
  averagePower?: number;
  maxPower?: number;
  normalizedPower?: number;
  averageCadence?: number;
  maxCadence?: number;
  averageSpeed?: number;
  maxSpeed?: number;
}

// API Options
export interface GetWorkoutsOptions {
  includeDeleted?: boolean;
}

// Client Options
export interface ClientOptions {
  username?: string;
  password?: string;
  headless?: boolean;
}

// HTTP Client types
export interface HttpClientConfig {
  baseUrl: string;
  rateLimitMs: number;
}

export interface RequestOptions {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  headers?: Record<string, string>;
}

// Fitness Metrics (CTL/ATL/TSB)
export interface FitnessMetrics {
  date: string;
  ctl: number;
  atl: number;
  tsb: number;
  dailyTss?: number;
}

// Peaks / Personal Records
export type PeakSport = "Bike" | "Run";
export type PeakType =
  | "power5sec"
  | "power10sec"
  | "power20sec"
  | "power30sec"
  | "power1min"
  | "power2min"
  | "power5min"
  | "power10min"
  | "power20min"
  | "power30min"
  | "power60min"
  | "power90min"
  | "speed400m"
  | "speed800m"
  | "speed1K"
  | "speed1mi"
  | "speed2K"
  | "speed5K"
  | "speed10K"
  | "speed15K"
  | "speed20K"
  | "speedHM"
  | "speed25K"
  | "speed30K"
  | "speedM"
  | "speed50K";

export interface PeakData {
  type: PeakType;
  value: number;
  unit: string;
  workoutId?: number;
  workoutDate?: string;
  workoutTitle?: string;
}

export interface PeaksResponse {
  sport: PeakSport;
  peaks: PeakData[];
}

export interface WorkoutPeaks {
  workoutId: number;
  peaks: PeakData[];
}

export interface GetPeaksOptions {
  startDate?: string;
  endDate?: string;
  limit?: number;
}

// Equipment
export interface Equipment {
  equipmentId: number;
  athleteId: number;
  type: number; // 1 = bike, 2 = shoes
  name: string;
  brand?: string;
  model?: string;
  notes?: string;
  dateOfPurchase?: string;
  retired: boolean;
  retiredDate?: string;
  isDefault: boolean;
  startingDistance: number;
  actualDistance: number;
  maxDistance: number;
  // Bike-specific
  wheels?: string;
  crankLengthMillimeters?: number;
}

// Events / Races
export interface RaceEvent {
  id: number;
  personId: number;
  eventDate: string;
  name: string;
  eventType: string;
  description?: string;
  comment?: string;
  atpPriority?: "A" | "B" | "C";
  distance?: number;
  distanceUnits?: string;
  raceTypeDuration?: string;
  isHidden: boolean;
  isLocked: boolean;
  ctlTarget?: number;
  goals?: {
    distance?: number;
    time?: number;
    place?: number;
    finish?: boolean;
    pr?: boolean;
  };
}

// Training Zones
export interface Zone {
  label: string;
  minimum: number;
  maximum: number;
}

export interface HeartRateZone {
  threshold: number;
  maximumHeartRate: number;
  restingHeartRate: number;
  calculationMethod: number;
  workoutTypeId: number;
  zones: Zone[];
}

export interface PowerZone {
  threshold: number;
  calculationMethod: number;
  workoutTypeId: number;
  zones: Zone[];
}

export interface SpeedZone {
  threshold: number;
  calculationMethod: number;
  workoutTypeId: number;
  distance: number;
  zones: Zone[];
}

export interface AthleteSettings {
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

// Availability
export interface Availability {
  id: number;
  personId: number;
  startDate: string;
  endDate: string;
  type: number;
  description?: string;
  reason?: string;
  limitedAvailability: boolean;
  availableSportTypes?: number[];
}

// Calendar Notes
export interface CalendarNote {
  id: number;
  athleteId: number;
  noteDate: string;
  title: string;
  description?: string;
  isHidden: boolean;
  createdDate: string;
  modifiedDate: string;
}

// Workout Types
export interface WorkoutSubType {
  id: number;
  name: string;
}

export interface WorkoutType {
  id: number;
  name: string;
  subTypes: WorkoutSubType[];
}
