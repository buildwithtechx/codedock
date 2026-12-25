import type { BaseResponse, PaginatedData } from '#/interfaces/base';

export type RuntimeMode = 'web' | 'worker' | 'static';
export type BuildEngine =
  'nixpacks' | 'dockerfile' | 'buildpacks' | 'static' | 'railpack' | 'serverless';
export type ServiceStatus = 'created' | 'building' | 'running' | 'stopped' | 'error';
export type DeploymentStatus =
  | 'pending'
  | 'BUILDING'
  | 'PULLING'
  | 'CLONING'
  | 'READY'
  | 'ACTIVE'
  | 'REMOVED'
  | 'SLEPT'
  | 'FAILED'
  | 'SUCCESS';
export type JobStatus = 'active' | 'inactive' | 'running' | 'completed' | 'failed' | 'error';
export type PRPreviewStatus = 'active' | 'inactive' | 'building' | 'failed';

export interface EnvExampleVariableSuggestion {
  key: string;
  value: string;
  label: string;
  sourcePath: string;
}

export interface AppService {
  id: string;
  projectId: string;
  environmentId: string;
  name: string;
  repositoryUrl: string;
  imageRef?: string;
  branch: string;
  rootDirectory: string;
  runtimeMode: RuntimeMode;
  installCommand: string;
  buildCommand: string;
  startCommand: string;
  dockerfilePath: string;
  buildEngine: BuildEngine;
  internalPort: number;
  domain: string;
  staticOutput: string;
  healthCheckPath: string;
  containerId: string;
  status: ServiceStatus;
  createdAt: string;
  updatedAt: string;
  cpuLimit?: number;
  memoryLimit?: number;
  swapDisabled?: boolean;
  enablePRPreviews: boolean;
  maintenanceMode: boolean;
  optimize: boolean;
  stack?: string;
  stopGracePeriodSeconds?: number;
  icon?: string;
  deployToken?: string;
  appId?: string;
  replicas?: number;
  spaFallback?: boolean;
}

export interface Deployment {
  id: string;
  serviceId: string;
  environmentId: string;
  projectId: string;
  status: DeploymentStatus;
  branch?: string;
  commitHash?: string;
  commitMessage?: string;
  trigger?: string;
  version?: number;
  commitShaBefore?: string;
  buildLogs?: string;
  containerId?: string;
  artifactRetainedAt?: string | null;
  pinned?: boolean;
  resourceIssue?: string;
  restartLoop?: string;
  createdAt: string;
  updatedAt: string;
  finishedAt?: string;
}

export interface OrganizationDeployment extends Deployment {
  projectName: string;
  serviceName: string;
}

export interface ListOrganizationDeploymentsParams {
  projectId?: string;
  serviceId?: string;
  status?: string;
  search?: string;
  days?: number;
  page?: number;
  limit?: number;
}

export interface ServiceMetric {
  timestamp: string;
  cpuPercent: number;
  memoryMB: number;
  networkRxKB: number;
  networkTxKB: number;
  status?: string;
  cpuUsagePercentage?: number;
  memoryUsageBytes?: number;
  memoryLimitBytes?: number;
}

export interface Variable {
  id: string;
  serviceId: string;
  projectId: string;
  environmentId: string;
  key: string;
  value: string;
  isSecret: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface Job {
  id: string;
  projectId?: string;
  serviceId: string;
  name: string;
  schedule: string;
  command: string;
  status: JobStatus;
  lastRunAt?: string;
  lastOutput: string;
  createdAt: string;
  updatedAt: string;
}

export interface PRPreview {
  id: string;
  serviceId: string;
  projectId: string;
  prNumber: number;
  branch: string;
  commitHash: string;
  status: PRPreviewStatus;
  previewDomain: string;
  containerId: string;
  createdAt: string;
  updatedAt: string;
}

export interface CreateAppServiceRequest {
  id?: string;
  projectId: string;
  name: string;
  repositoryUrl: string;
  imageRef?: string;
  branch: string;
  rootDirectory: string;
  runtimeMode: RuntimeMode;
  installCommand: string;
  buildCommand: string;
  startCommand: string;
  dockerfilePath: string;
  buildEngine: BuildEngine;
  internalPort: number;
  domain: string;
  staticOutput: string;
  healthCheckPath: string;
  cpuLimit?: number;
  memoryLimit?: number;
  swapDisabled?: boolean;
  stack?: string;
  spaFallback?: boolean;
}

export interface UpdateAppServiceRequest {
  name: string;
  repositoryUrl: string;
  imageRef?: string;
  branch: string;
  rootDirectory: string;
  runtimeMode: RuntimeMode;
  installCommand: string;
  buildCommand: string;
  startCommand: string;
  dockerfilePath: string;
  buildEngine: BuildEngine;
  internalPort: number;
  domain: string;
  staticOutput: string;
  healthCheckPath: string;
  containerId: string;
  status: ServiceStatus;
  cpuLimit?: number;
  memoryLimit?: number;
  swapDisabled?: boolean;
  icon?: string;
  deployToken?: string;
  enablePRPreviews?: boolean;
  maintenanceMode?: boolean;
  optimize?: boolean;
  stack?: string;
  stopGracePeriodSeconds?: number;
  spaFallback?: boolean;
}

export interface TriggerDeploymentRequest {
  commitId?: string;
}

export interface CreateServiceVarRequest {
  key: string;
  value: string;
  isSecret: boolean;
  expectedTopologyRevision?: string;
}

export interface UpdateServiceVarRequest {
  key: string;
  value: string;
  isSecret: boolean;
}

export interface CreateJobRequest {
  projectId?: string;
  serviceId: string;
  name: string;
  schedule: string;
  command: string;
}

export interface UpdateJobRequest {
  name?: string;
  schedule?: string;
  command?: string;
  status?: JobStatus;
}

export type ListAppsResponse = BaseResponse<AppService[]>;
export type GetAppResponse = BaseResponse<AppService>;
export type CreateAppResponse = BaseResponse<AppService>;
export type UpdateAppResponse = BaseResponse<AppService>;

export type ListDeploymentsResponse = BaseResponse<PaginatedData<Deployment>>;
export type ListOrganizationDeploymentsResponse = BaseResponse<
  PaginatedData<OrganizationDeployment>
>;
export type TriggerDeploymentResponse = BaseResponse<Deployment>;
export type RollbackDeploymentResponse = BaseResponse<Deployment>;
export type GetDeploymentResponse = BaseResponse<Deployment>;
export type CancelDeploymentResponse = BaseResponse<null>;
export type TogglePinResponse = BaseResponse<{ id: string; pinned: boolean }>;
export type GetDeploymentLogsResponse = BaseResponse<{ id?: string; buildLogs?: string } | string>;
export type GetServiceMetricsResponse = BaseResponse<ServiceMetric>;

export type ListVariablesResponse = BaseResponse<Variable[]>;
export type SetVariablesResponse = BaseResponse<Variable[]>;
export type ListJobsResponse = BaseResponse<Job[]>;
export type GetJobResponse = BaseResponse<Job>;
export type CreateJobResponse = BaseResponse<Job>;
export type ListPRPreviewsResponse = BaseResponse<PRPreview[]>;

export interface DeploymentFailureExplanation {
  summary: string;
  cause: string;
  suggestedFix: string;
  confidence: 'low' | 'medium' | 'high';
  commands: string[];
  relatedLogLines: string[];
}
export type ExplainDeploymentResponse = BaseResponse<DeploymentFailureExplanation>;

export interface RuntimeOperationStatus {
  status: string;
  error: string;
}
