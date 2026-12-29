export type MonitorStatus = "pending" | "up" | "degraded" | "down" | "paused";

export interface User {
  email_verified: boolean;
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
  headers: string; // JSON object as a string
  body: string;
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
  method: string;
  headers: Record<string, string>;
  body: string;
  expected_status: string;
  timeout_seconds: number;
  interval_seconds: number;
  failure_threshold: number;
  slow_threshold_ms: number;
  keyword: string;
  group: string;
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
  active_incidents: number;
  recent_incidents: Incident[];
}

export interface Timeseries {
  range: string;
  bucket_seconds: number;
  points: SeriesPoint[];
  estimated_downtime_seconds: number;
}

export interface Incident {
  id: string;
  monitor_id: string;
  monitor_name: string;
  monitor_url: string;
  title: string;
  description: string;
  severity: "critical" | "minor";
  status: "active" | "resolved";
  cause: string;
  started_at: string;
  resolved_at: string | null;
  duration_seconds: number;
}

export interface IncidentUpdate {
  id: number;
  incident_id: string;
  kind: "system" | "note";
  message: string;
  author_name: string;
  created_at: string;
}

export interface Server {
  id: string;
  name: string;
  hostname: string;
  last_seen_at: string | null;
  online: boolean;
}

export interface ServerMetric {
  at: string;
  cpu_percent: number;
  mem_used: number;
  mem_total: number;
  disk_used: number;
  disk_total: number;
  net_rx_bps: number;
  net_tx_bps: number;
  uptime_seconds: number;
}
