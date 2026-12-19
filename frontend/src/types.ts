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
  slow_threshold_ms: number;
  last_checked_at: string | null;
  last_response_ms: number | null;
  last_error: string;
  consecutive_failures: number;
  created_at: string;
}

export interface CheckResult {
  id: number;
  checked_at: string;
  success: boolean;
  status_code: number;
  response_ms: number;
  error_type: string;
  error_message: string;
  region: string;
}

export interface Stats {
  range: string;
  total_checks: number;
  failed_checks: number;
  uptime_percent: number | null;
  avg_response_ms: number;
  min_response_ms: number;
  max_response_ms: number;
}

export interface MonitorInput {
  name: string;
  url: string;
  method?: string;
  interval_seconds?: number;
  group?: string;
}

export interface SeriesPoint {
  time: string;
  total_checks: number;
  failed_checks: number;
  uptime_percent: number;
  avg_response_ms: number;
  min_response_ms: number;
  max_response_ms: number;
  downtime_seconds: number;
}

export interface Activity {
  id: number;
  checked_at: string;
  success: boolean;
  status_code: number;
  response_ms: number;
  error_type: string;
  error_message: string;
  monitor_id: string;
  monitor_name: string;
}

export interface Overview {
  range: string;
  monitors: { total: number; up: number; degraded: number; down: number; paused: number; pending: number };
  total_checks: number;
  failed_checks: number;
  uptime_percent: number | null;
  avg_response_ms: number;
  series: SeriesPoint[];
  recent: Activity[];
}

export interface Timeseries {
  range: string;
  bucket_seconds: number;
  points: SeriesPoint[];
  estimated_downtime_seconds: number;
}
