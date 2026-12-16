export type MonitorStatus = "pending" | "up" | "degraded" | "down" | "paused";

export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
}

export interface Monitor {
  id: string;
  name: string;
  url: string;
  method: string;
  expected_status: string;
  timeout_seconds: number;
  interval_seconds: number;
  failure_threshold: number;
  keyword: string;
  group: string;
  paused: boolean;
  status: MonitorStatus;
  created_at: string;
}

export interface MonitorInput {
  name: string;
  url: string;
  method?: string;
  interval_seconds?: number;
  group?: string;
}
