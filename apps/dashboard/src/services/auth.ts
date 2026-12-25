import type {
  AuthCredentials,
  AuthResponse,
  DeviceAuthorizeResponse,
  DeviceCodeResponse,
  DeviceVerifyResponse,
  Disable2FAResponse,
  ForgotPasswordResponse,
  LoginResponse,
  RegisterCredentials,
  RegisterResponse,
  ResetPasswordResponse,
  Setup2FAResponseType,
  SetupCredentials,
  SetupResponse,
  Verify2FARequest,
  Verify2FAResponse,
} from '#/interfaces/auth';
import { apiClient } from '#/lib/api-client';
import { handleApiError } from '#/lib/error';

export const authService = {
  login: async (credentials: AuthCredentials): Promise<AuthResponse> => {
    try {
      const response = await apiClient.post<LoginResponse>('/auth/signin', credentials);
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  register: async (details: RegisterCredentials): Promise<AuthResponse> => {
    try {
      const response = await apiClient.post<RegisterResponse>('/auth/signup', details);
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  setup: async (details: SetupCredentials): Promise<AuthResponse> => {
    try {
      const response = await apiClient.post<SetupResponse>('/system/setup', details);
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  logout: async (): Promise<void> => {
    try {
      await apiClient.post('/auth/logout');
    } catch (error) {
      throw handleApiError(error);
    }
  },

  forgotPassword: async (email: string): Promise<ForgotPasswordResponse> => {
    try {
      return await apiClient.post<ForgotPasswordResponse>('/auth/forgot-password', { email });
    } catch (error) {
      throw handleApiError(error);
    }
  },

  resetPassword: async (token: string, newPassword: string): Promise<ResetPasswordResponse> => {
    try {
      return await apiClient.post<ResetPasswordResponse>('/auth/reset-password', {
        token,
        newPassword,
      });
    } catch (error) {
      throw handleApiError(error);
    }
  },

  setup2FA: async (): Promise<Setup2FAResponseType> => {
    try {
      return await apiClient.post<Setup2FAResponseType>('/auth/2fa/setup');
    } catch (error) {
      throw handleApiError(error);
    }
  },

  verify2FA: async (payload: Verify2FARequest): Promise<Verify2FAResponse> => {
    try {
      return await apiClient.post<Verify2FAResponse>('/auth/2fa/verify', payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  disable2FA: async (payload: Verify2FARequest): Promise<Disable2FAResponse> => {
    try {
      return await apiClient.post<Disable2FAResponse>('/auth/2fa/disable', payload);
    } catch (error) {
      throw handleApiError(error);
    }
  },

  verifyDeviceCode: async (code: string): Promise<DeviceVerifyResponse> => {
    try {
      const response = await apiClient.get<{ data: DeviceVerifyResponse }>(
        `/auth/device/verify?code=${encodeURIComponent(code)}`
      );
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  authorizeDevice: async (
    userCode: string,
    action: 'approve' | 'deny'
  ): Promise<DeviceAuthorizeResponse> => {
    try {
      const response = await apiClient.post<{ data: DeviceAuthorizeResponse }>(
        '/auth/device/authorize',
        { userCode, action }
      );
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  createDeviceCode: async (clientName?: string): Promise<DeviceCodeResponse> => {
    try {
      const response = await apiClient.post<{ data: DeviceCodeResponse }>('/auth/device/code', {
        clientName,
      });
      return response.data;
    } catch (error) {
      throw handleApiError(error);
    }
  },

  resendVerificationEmail: async (email?: string): Promise<void> => {
    try {
      await apiClient.post('/auth/email/resend', { email });
    } catch (error) {
      throw handleApiError(error);
    }
  },

  verifyEmail: async (token: string): Promise<void> => {
    try {
      await apiClient.post('/auth/email/verify', { token });
    } catch (error) {
      throw handleApiError(error);
    }
  },
};
