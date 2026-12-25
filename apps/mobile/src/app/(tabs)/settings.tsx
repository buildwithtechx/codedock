import type { BottomSheetModal } from '@gorhom/bottom-sheet';
import { useRouter } from 'expo-router';
import { useRef, useState } from 'react';
import {
  ActivityIndicator,
  Pressable,
  ScrollView,
  StyleSheet,
  Switch,
  Text,
  TextInput,
  View,
} from 'react-native';
import { toast } from 'sonner-native';
import { AuthModeSelector } from '@/components/AuthModeSelector';
import { ConfirmSheet } from '@/components/ConfirmSheet';
import { ConnectedStatusCard } from '@/components/ConnectedStatusCard';
import { DEFAULT_CLOUD_URL, MobileApi } from '@/services/api';
import { registerForPushNotificationsAsync } from '@/services/notifications';
import { clearQueryCache } from '@/services/queryClient';
import { MobileStorage } from '@/services/storage';
import { useAppStore } from '@/store/useAppStore';
import { useAppTheme } from '@/theme';

export default function SettingsScreen() {
  const router = useRouter();
  const { colors } = useAppTheme();
  const { connection, setConnection, setApps, setProjects } = useAppStore();
  const signOutSheetRef = useRef<BottomSheetModal>(null);

  const [mode, setMode] = useState<'cloud' | 'self-hosted'>(
    connection?.mode || (connection?.url?.includes('codedock') ? 'cloud' : 'self-hosted')
  );
  const [url, setUrl] = useState(connection?.url || DEFAULT_CLOUD_URL);
  const [token, setToken] = useState(connection?.token || '');
  const [loading, setLoading] = useState(false);
  const [pushEnabled, setPushEnabled] = useState(true);

  const handleModeChange = (newMode: 'cloud' | 'self-hosted') => {
    setMode(newMode);
    setUrl(newMode === 'cloud' ? DEFAULT_CLOUD_URL : url === DEFAULT_CLOUD_URL ? '' : url);
  };

  const onConnect = async () => {
    const targetUrl = mode === 'cloud' ? url || DEFAULT_CLOUD_URL : url.trim();
    const cleanToken = token.trim();

    if (!targetUrl || !cleanToken) {
      toast.error('Validation Error', {
        description: 'Instance URL and PAT token are required.',
      });
      return;
    }

    setLoading(true);
    try {
      const meta = await MobileApi.getMeta(targetUrl);
      const me = await MobileApi.getMe(targetUrl, cleanToken);

      if (
        !connection ||
        connection.url !== targetUrl ||
        connection.token !== cleanToken ||
        connection.userEmail !== me.email
      ) {
        await clearQueryCache();
      }
      await MobileStorage.saveConnection(targetUrl, cleanToken, me.email, mode);
      setConnection({
        url: targetUrl,
        token: cleanToken,
        mode,
        userEmail: me.email,
        userName: me.name,
        version: meta.version,
      });

      if (pushEnabled) {
        await registerForPushNotificationsAsync(targetUrl, cleanToken);
      }

      toast.success('Connection Saved', {
        description: `Connected to Codedock (${meta.version}) as ${me.email}`,
      });
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : String(err);
      toast.error('Connection Failed', { description: msg });
    } finally {
      setLoading(false);
    }
  };

  const onDisconnect = () => {
    signOutSheetRef.current?.present();
  };

  const handleConfirmDisconnect = async () => {
    await MobileStorage.clearConnection();
    await clearQueryCache();
    setConnection(null);
    setApps([]);
    setProjects([]);
    toast.info('Signed Out', { description: 'Credentials cleared.' });
    router.replace('/');
  };

  return (
    <ScrollView
      style={[styles.container, { backgroundColor: colors.background }]}
      contentContainerStyle={styles.content}
      keyboardShouldPersistTaps="handled"
    >
      <Text style={[styles.headerTitle, { color: colors.text }]}>Platform Connection</Text>

      <AuthModeSelector mode={mode} onModeChange={handleModeChange} />

      {mode === 'cloud' ? (
        <View
          style={[
            styles.cloudBanner,
            { backgroundColor: colors.surface, borderColor: colors.border },
          ]}
        >
          <Text style={[styles.cloudBannerText, { color: colors.textSecondary }]}>
            Connected to Codedock Cloud service ({DEFAULT_CLOUD_URL}).
          </Text>
        </View>
      ) : (
        <>
          <Text style={[styles.label, { color: colors.textSecondary }]}>Instance URL</Text>
          <TextInput
            style={[
              styles.input,
              { backgroundColor: colors.surface, borderColor: colors.border, color: colors.text },
            ]}
            placeholder="https://codedock.example.com"
            placeholderTextColor={colors.textMuted}
            value={url}
            onChangeText={setUrl}
            autoCapitalize="none"
            autoCorrect={false}
          />
        </>
      )}

      <Text style={[styles.label, { color: colors.textSecondary }]}>
        Personal Access Token (PAT)
      </Text>
      <TextInput
        style={[
          styles.input,
          { backgroundColor: colors.surface, borderColor: colors.border, color: colors.text },
        ]}
        placeholder="pat_..."
        placeholderTextColor={colors.textMuted}
        value={token}
        onChangeText={setToken}
        secureTextEntry
        autoCapitalize="none"
        autoCorrect={false}
      />

      <View style={styles.switchRow}>
        <View style={{ flex: 1, marginRight: 12 }}>
          <Text style={[styles.switchLabel, { color: colors.text }]}>Push Notifications</Text>
          <Text style={[styles.switchSub, { color: colors.textMuted }]}>
            Receive alerts on deployment and server events
          </Text>
        </View>
        <Switch
          value={pushEnabled}
          onValueChange={setPushEnabled}
          trackColor={{ false: colors.border, true: colors.primary }}
        />
      </View>

      <Pressable
        style={[styles.button, { backgroundColor: colors.primary }]}
        onPress={onConnect}
        disabled={loading}
      >
        {loading ? (
          <ActivityIndicator color="#FFFFFF" />
        ) : (
          <Text style={styles.buttonText}>
            {connection ? 'Update Connection' : 'Connect to Instance'}
          </Text>
        )}
      </Pressable>

      {connection ? (
        <ConnectedStatusCard connection={connection} onDisconnect={onDisconnect} />
      ) : null}

      <ConfirmSheet
        sheetRef={signOutSheetRef}
        title="Sign Out / Disconnect"
        description="Clear stored credentials and cached data from this device?"
        confirmLabel="Sign Out"
        destructive
        icon="logout"
        onConfirm={handleConfirmDisconnect}
      />
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1 },
  content: { padding: 20 },
  headerTitle: { fontSize: 18, fontWeight: 'bold', marginBottom: 14 },
  cloudBanner: { borderWidth: 1, borderRadius: 8, padding: 12, marginBottom: 16 },
  cloudBannerText: { fontSize: 13, lineHeight: 18 },
  label: { fontSize: 13, marginBottom: 6 },
  input: { borderWidth: 1, borderRadius: 8, padding: 12, fontSize: 14, marginBottom: 14 },
  switchRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: 20,
  },
  switchLabel: { fontSize: 14, fontWeight: '500' },
  switchSub: { fontSize: 11, marginTop: 2 },
  button: { borderRadius: 10, padding: 14, alignItems: 'center', marginBottom: 16 },
  buttonText: { color: '#FFFFFF', fontWeight: '600', fontSize: 15 },
});
