// User and authentication types
export interface User {
  id: string;
  username: string;
  name: string;
  login_type: string;
  role: string;
}

export interface UserWithGroups extends User {
  groups: Group[];
}

export interface UserProfileResponse {
  id: string;
  username: string;
  name: string;
  role: string;
  groups?: string[];
}

export interface AppInfoResponse {
  version: string;
  commit: string;
  build_date: string;
  default_timezone: string;
  branding?: BrandingInfo;
}

export interface BrandingInfo {
  app_name?: string;
  logo_url?: string;
  logo_light_url?: string;
  icon_url?: string;
  favicon_url?: string;
  has_theme_css?: boolean;
}

export interface AuthReq {
  username: string;
  password: string;
}

export interface SSOProvider {
  id: string;
  label: string;
}

// Group types
export interface Group {
  id: string;
  name: string;
  description: string;
  users: User[];
}

export interface GroupWithUsers extends Group {
  users: User[];
}

// Flow types
export interface Schedule {
  name?: string;
  cron: string;
  timezone: string;
}

export interface UserSchedule {
  uuid: string;
  flow_slug: string;
  flow_name: string;
  name: string;
  cron: string;
  timezone: string;
  inputs: Record<string, any>;
  created_by: string;
  is_active: boolean;
  is_user_created: boolean;
  created_at: string;
  updated_at: string;
}

export interface ScheduleCreateReq {
  name?: string;
  cron: string;
  timezone: string;
  inputs: Record<string, any>;
  is_active?: boolean;
}

export interface ScheduleUpdateReq {
  name?: string;
  cron?: string;
  timezone?: string;
  inputs?: Record<string, any>;
  is_active?: boolean;
}

export interface SchedulesPaginateResponse {
  schedules: UserSchedule[];
  page_count: number;
  total_count: number;
}

export interface UpcomingRun {
  type: 'cron' | 'scheduled';
  name?: string;
  cron?: string;
  timezone?: string;
  exec_id?: string;
  scheduled_at: string;
}

export interface UpcomingRunsPaginateResponse {
  runs: UpcomingRun[];
  page_count: number;
  total_count: number;
}

export interface Notify {
  channel: string;
  config: Record<string, any>;
  events: string[];
}

export interface Flow {
  metadata: FlowMeta;
  inputs: FlowInput[];
  actions: FlowAction[];
}

export interface FlowListItem {
  id: string;
  slug: string;
  name: string;
  description: string;
  prefix: string;
  schedules: Schedule[];
  step_count: number;
  next_run?: string;
  next_run_name?: string;
  last_run?: FlowLastRun;
}

export interface FlowLastRun {
  exec_id: string;
  status: ExecutionStatus;
  created_at: string;
  started_at?: string;
  completed_at?: string;
}

export interface FlowInput {
  name: string;
  label: string;
  description: string;
  required: boolean;
  type:
    | "string"
    | "number"
    | "password"
    | "file"
    | "datetime"
    | "checkbox"
    | "select"
    | "node";
  options: string[];
  default?: string;
  default_dynamic?: boolean;
  multiple?: boolean;
  max_file_size?: number;
}

export interface FlowInputsResp {
  inputs: FlowInput[];
  options_request_id?: string;
}

export interface FlowMeta {
  version?: number;
  id: string;
  name: string;
  description: string;
  prefix: string;
  schedules: Schedule[];
  namespace: string;
  allow_overlap: boolean;
  user_schedulable: boolean;
  max_retries: number;
  execution_mode?: ExecutionMode;
}

export type ExecutionMode = "sequential" | "dag";

export interface FlowAction {
  id: string;
  name: string;
  executor: string;
  approval: boolean;
  allow_node_override?: boolean;
  on: string[];
  needs?: string[];
}

export interface ScheduledExecution {
  exec_id: string;
  scheduled_at: string;
}

export interface FlowMetaResp {
  meta: FlowMeta;
  actions: FlowAction[];
  scheduled_executions: ScheduledExecution[];
}

export interface FlowListResponse {
  flows: FlowListItem[];
}

export interface FlowTriggerResp {
  exec_id: string;
}

export interface FlowLogResp {
  action_id: string;
  message_type: "log" | "error" | "result" | "approval";
  value: string;
  results?: Record<string, string>;
}

export interface NodeImportError {
  row: number;
  name?: string;
  error: string;
}

export interface NodeImportResp {
  imported: number;
  errors: NodeImportError[];
}

// Node types
export interface NodeAuth {
  method: "private_key" | "password";
  credential_id: string;
}

export interface NodeReq {
  name: string;
  hostname: string;
  port: number;
  username: string;
  connection_type: "ssh" | "qssh";
  tags: string[];
  auth: NodeAuth;
}

export interface NodeResp {
  id: string;
  name: string;
  hostname: string;
  port: number;
  username: string;
  os_family: string;
  connection_type: string;
  tags: string[];
  auth: NodeAuth;
}

export interface ExecutionStatsResp {
  completed: number;
  errored: number;
  cancelled: number;
  running: number;
  pending: number;
  pending_approval: number;
}

export interface NodeStatsResp {
  total_hosts: number;
  ssh_hosts: number;
  qssh_hosts: number;
}

// Credential types
export interface CredentialReq {
  name: string;
  key_type: "private_key" | "password";
  key_data: string;
}

export interface CredentialResp {
  id: string;
  name: string;
  key_type: string;
  last_accessed: string;
}

// Namespace types
export interface NamespaceReq {
  name: string;
}

export interface Namespace {
  id: string;
  name: string;
}

export interface NamespaceResp {
  id: string;
  name: string;
}

export interface NamespacesPaginateResponse
  extends PaginatedResponse<NamespaceResp> {
  namespaces: NamespaceResp[];
  page_count: number;
  total_count: number;
}

export interface NamespaceMemberReq {
  subject_id: string;
  subject_type: "user" | "group";
  role: "user" | "operator" | "reviewer" | "admin";
}

export interface NamespaceMemberResp {
  id: string;
  subject_id: string;
  subject_name: string;
  subject_type: string;
  role: string;
  created_at: string;
  updated_at: string;
}

export interface NamespaceMembersResponse {
  members: NamespaceMemberResp[];
}

// Approval types
export interface ApprovalActionReq {
  action: string;
}

export interface ApprovalActionResp {
  id: string;
  status: string;
  message: string;
}

export interface ApprovalResp {
  id: string;
  action_id: string;
  flow_name: string;
  status: string;
  exec_id: string;
  requested_by: string;
  created_at: string;
  updated_at: string;
}

export interface ApprovalDetailsResp {
  id: string;
  action_id: string;
  status: string;
  exec_id: string;
  inputs?: any;
  flow_name: string;
  flow_id: string;
  flow_version?: number;
  requested_by: string;
  approved_by?: string;
  created_at: string;
  updated_at: string;
}

// Execution types
export type ExecutionStatus =
  | "cancelled"
  | "pending"
  | "completed"
  | "errored"
  | "pending_approval"
  | "running";

export interface ExecutionSummary {
  flow_version?: number;
  active_version?: number;
  id: string;
  flow_name: string;
  flow_id: string;
  status: ExecutionStatus;
  trigger_type: string;
  schedule_name?: string;
  input?: any;
  triggered_by: string;
  current_action_id: string;
  created_at: string;
  started_at: string;
  completed_at: string;
  duration: string;
  scheduled_at?: string;
  action_retries?: Record<string, number>;
  action_states?: Record<string, ActionState>;
}

export type ActionStatus =
  | "pending"
  | "running"
  | "completed"
  | "failed"
  | "skipped"
  | "blocked"
  | "cancelled";

export interface ActionState {
  status: ActionStatus;
  started_at?: string;
  finished_at?: string;
  error?: string;
}

// Pagination types
export interface PaginateRequest {
  filter?: string;
  page?: number;
  count_per_page?: number;
}

export interface ExecutionsListRequest extends PaginateRequest {
  status?: ExecutionStatus[];
  from?: string;
  to?: string;
}

export interface ApprovalPaginateRequest extends PaginateRequest {
  status?: "pending" | "approved" | "rejected" | "";
}

export interface NodePaginateRequest extends PaginateRequest {
  tags?: string[];
}

export interface PaginatedResponse<T> {
  page_count: number;
  total_count: number;
}

export interface UsersPaginateResponse
  extends PaginatedResponse<UserWithGroups> {
  users: UserWithGroups[];
}

export interface GroupsPaginateResponse
  extends PaginatedResponse<GroupWithUsers> {
  groups: GroupWithUsers[];
}

export interface FlowsPaginateResponse extends PaginatedResponse<FlowListItem> {
  flows: FlowListItem[];
}

export interface NodesPaginateResponse extends PaginatedResponse<NodeResp> {
  nodes: NodeResp[];
}

export interface CredentialsPaginateResponse
  extends PaginatedResponse<CredentialResp> {
  credentials: CredentialResp[];
}

// Flow secrets types
export interface FlowSecretReq {
  key: string;
  value: string;
  description?: string;
}

export interface FlowSecretUpdateReq {
  value: string;
  description?: string;
}

export interface FlowSecretResp {
  id: string;
  key: string;
  description?: string;
  created_at: string;
  updated_at: string;
}

// Namespace secrets types
export interface NamespaceSecretReq {
  key: string;
  value: string;
  description?: string;
}

export interface NamespaceSecretUpdateReq {
  value: string;
  description?: string;
}

export interface NamespaceSecretResp {
  id: string;
  key: string;
  description?: string;
  created_at: string;
  updated_at: string;
}

export interface ApprovalsPaginateResponse
  extends PaginatedResponse<ApprovalResp> {
  approvals: ApprovalResp[];
}

export interface ExecutionsPaginateResponse
  extends PaginatedResponse<ExecutionSummary> {
  executions: ExecutionSummary[];
}

// Flow group types
export interface FlowGroupResp {
  id: string;
  prefix: string;
  description: string;
  flow_count: number;
}

export interface FlowGroupsResponse {
  groups: FlowGroupResp[];
}

export interface FlowGroupDetail {
  id: string;
  name: string;
  description: string;
}

export interface GroupAccessResp {
  prefix: string;
  created_at: string;
}

export interface GroupAccessListResp {
  groups: GroupAccessResp[];
}

// Group access types
export interface GroupAccessReq {
  group_id: string;
}

// Additional request types from swagger
export interface CreateUserReq {
  name: string;
  username: string;
}

export interface UpdateUserReq {
  name: string;
  username: string;
  groups: string[];
}

export interface CreateGroupReq {
  name: string;
  description?: string;
}

// Executor types
export interface ExecutorConfigResponse {
  [key: string]: any;
}

export type ExecutorCapability =
  | 'remote_execution'
  | 'environment_variables'
  | 'file_transfer'
  | 'streaming_output'
  | 'node_dispatch';

export interface ExecutorInfo {
  name: string;
  capabilities: ExecutorCapability[];
}

export interface ExecutorsListResponse {
  executors: ExecutorInfo[];
}

// Error types
export interface FlowInputValidationError {
  field: string;
  error: string;
}

export interface ApiErrorResponse {
  error: string;
  code?: string;
  details?: Record<string, string> | FlowInputValidationError;
}

// Flow creation types
export interface FlowCreateReq {
  metadata: FlowMetaReq;
  inputs: FlowInputReq[];
  actions: FlowActionReq[];
  outputs?: Record<string, any>[];
  notify?: Notify[];
}

export interface FlowMetaReq {
  name: string;
  description?: string;
  prefix?: string;
  schedules?: Schedule[];
  allow_overlap?: boolean;
  user_schedulable?: boolean;
  max_retries?: number;
  execution_mode?: ExecutionMode;
}

export interface RemoteOptionsReq {
  url: string;
  method?: string;
  headers?: Record<string, string>;
}

export interface FlowInputReq {
  name: string;
  type:
    | "string"
    | "number"
    | "password"
    | "file"
    | "datetime"
    | "checkbox"
    | "select"
    | "node";
  label?: string;
  description?: string;
  validation?: string;
  required?: boolean;
  default?: string;
  options?: string[];
  multiple?: boolean;
  remote_options?: RemoteOptionsReq;
  max_file_size?: number;
}

export interface FlowActionReq {
  id?: string;
  name: string;
  executor: "script" | "docker";
  with: Record<string, any>;
  approval?: boolean;
  allow_node_override?: boolean;
  variables?: Record<string, any>[];
  /** Accepted by the API but not acted on by the scheduler. */
  condition?: string;
  on?: string[];
  needs?: string[];
}

export interface FlowCreateResp {
  id: string;
}

export interface FlowUpdateReq {
  prefix?: string;
  schedules: Schedule[];
  allow_overlap?: boolean;
  user_schedulable?: boolean;
  max_retries?: number;
  description?: string;
  execution_mode?: ExecutionMode;
  inputs: FlowInputReq[];
  actions: FlowActionReq[];
  outputs?: Record<string, any>[];
  notify?: Notify[];
}

// Table component types
export interface TableColumn<T = any> {
  key: string;
  header: string;
  width?: string;
  render?: (value: any, row: T) => string;
  component?: any;
  componentProps?: any;
  sortable?: boolean;
}

export interface TableAction<T = any> {
  label: string;
  onClick?: (row: T, event?: Event) => void;
  href?: (row: T) => string;
  className?: string;
  visible?: (row: T) => boolean;
}

export interface TableProps<T = any> {
  columns: TableColumn<T>[];
  data: T[];
  onRowClick?: (row: T) => void;
  actions?: TableAction<T>[];
  loading?: boolean;
  emptyMessage?: string;
  emptyIcon?: string;
}

export type ApiTokenAccess = 'read_only' | 'read_write';

export interface ApiToken {
  uuid: string;
  label: string;
  access: ApiTokenAccess;
  last_used_at?: string;
  created_at: string;
}

export interface ApiTokenCreated extends ApiToken {
  token: string;
}

// ── Flow builder (create / edit editor state) ──
export type BuilderSection = 'general' | 'inputs' | 'actions' | 'notify' | 'secrets';

export interface BuilderAction {
  tempId: number;
  id: string;
  name: string;
  executor: string;
  with: Record<string, any>;
  withByExecutor: Record<string, Record<string, any>>;
  selectedNodes: string[];
  variables: Array<{ name: string; value: string }>;
  approval: boolean;
  allow_node_override: boolean;
  needs: string[];
}

export interface BuilderInput {
  name: string;
  type: FlowInputReq['type'];
  label: string;
  description: string;
  required: boolean;
  default: string;
  validation: string;
  options: string[];
  multiple?: boolean;
  useRemoteOptions?: boolean;
  remote_options?: RemoteOptionsReq;
  maxFileSizeMB?: number;
}

export interface BuilderMetadata {
  id: string;
  name: string;
  description: string;
  prefix: string;
  schedules: Schedule[];
  allow_overlap: boolean;
  user_schedulable: boolean;
  max_retries: number;
  execution_mode: '' | ExecutionMode;
}

export interface BuilderFlow {
  metadata: BuilderMetadata;
  inputs: BuilderInput[];
  actions: BuilderAction[];
  notifications: Notify[];
}

export interface FlowProblem {
  severity: 'error' | 'warning';
  message: string;
  section: BuilderSection;
  actionId?: string;
}

export interface FlowVersionListItem {
  version: number;
  checksum: string;
  created_at: string;
  active: boolean;
}

export interface FlowVersionsResponse {
  versions: FlowVersionListItem[];
  page_count: number;
  total_count: number;
}

export interface FlowVersionSource {
  version: number;
  format: string;
  source: string;
  created_at: string;
  active: boolean;
}

export interface FlowDiffLine {
  op: 'equal' | 'insert' | 'delete';
  old?: number;
  new?: number;
  text: string;
}

export interface FlowVersionDiff {
  from: number;
  to: number;
  lines: FlowDiffLine[];
}
