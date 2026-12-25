import type { ComposeStack, ComposeStackReview } from '#/features/projects/compose-stack-types';
import type { BaseResponse } from '#/interfaces/base';
import type { ComposeStackConfig } from '#/interfaces/compose';
import { apiClient } from '#/lib/api-client';
import { handleApiError } from '#/lib/error';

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
  ): Promise<BaseResponse<ComposeStackConfig>> => {
    try {
      const response = await apiClient.get<
        BaseResponse<
          | { stack: ComposeStack; content?: string; config?: string }
          | (ComposeStack & { content?: string; config?: string })
        >
      >(`/projects/${projectId}/stacks/${stackId}/config`);
      const payload = response.data;
      const stack = 'stack' in payload ? payload.stack : payload;
      const content =
        typeof payload.content === 'string'
          ? payload.content
          : typeof payload.config === 'string'
            ? payload.config
            : undefined;
      if (content === undefined) {
        throw new Error('Saved compose configuration was not returned by the server.');
      }
      return {
        ...response,
        data: { stack, content },
      };
    } catch (error) {
      throw handleApiError(error);
    }
  },
};
