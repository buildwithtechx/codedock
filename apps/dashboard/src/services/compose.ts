import type { BaseResponse } from '#/interfaces/base';
import { apiClient } from '#/lib/api-client';
import { handleApiError } from '#/lib/error';
import type { ComposeStack, ComposeStackReview } from '#/features/projects/compose-stack-types';

export const composeService = {
  listStacks: async (projectId: string): Promise<BaseResponse<ComposeStack[]>> => {
    try {
      return await apiClient.get<BaseResponse<ComposeStack[]>>(`/projects/${projectId}/stacks`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  reviewStack: async (
    projectId: string,
    payload: Record<string, unknown>
  ): Promise<BaseResponse<ComposeStackReview>> => {
    try {
      return await apiClient.post<BaseResponse<ComposeStackReview>>(
        `/projects/${projectId}/stacks/review`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  saveStack: async (
    projectId: string,
    payload: Record<string, unknown>
  ): Promise<BaseResponse<ComposeStack>> => {
    try {
      return await apiClient.post<BaseResponse<ComposeStack>>(
        `/projects/${projectId}/stacks`,
        payload
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },

  runStackAction: async (
    projectId: string,
    stackId: string,
    action: 'deploy' | 'cancel'
  ): Promise<void> => {
    try {
      await apiClient.post(`/projects/${projectId}/stacks/${stackId}/${action}`);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  getStackConfig: async (
    projectId: string,
    stackId: string
  ): Promise<BaseResponse<{ stack: ComposeStack; content: string }>> => {
    try {
      return await apiClient.get<BaseResponse<{ stack: ComposeStack; content: string }>>(
        `/projects/${projectId}/stacks/${stackId}/config`
      );
    } catch (error) {
      throw handleApiError(error);
    }
  },
};
