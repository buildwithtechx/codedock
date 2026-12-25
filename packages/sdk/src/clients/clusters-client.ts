import type { ComputeCluster } from '@codedock/contracts';
import type { HttpClient } from '../http';

export function createClustersOperations(http: HttpClient) {
  return {
    list: (projectId: string): Promise<ComputeCluster[]> =>
      http.get<ComputeCluster[]>(`/projects/${encodeURIComponent(projectId)}/clusters`),
  };
}
