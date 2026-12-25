import { FlashList } from '@shopify/flash-list';
import { useState } from 'react';
import {
  ActivityIndicator,
  Pressable,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import { toast } from 'sonner-native';
import { AppSheet } from '@/components/AppSheet';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';
import { useDeploymentsQuery } from '@/hooks/useDeployments';
import { MobileApi } from '@/services/api';
import { useAppStore } from '@/store/useAppStore';
import { useAppTheme } from '@/theme';
import { formatDuration, formatStatus } from '@/utils';

export default function DeploymentsScreen() {
  const { colors } = useAppTheme();
  const { connection } = useAppStore();
  const {
    data: deployments = [],
    isLoading,
    isError,
    error,
    isRefetching,
    refetch,
  } = useDeploymentsQuery();
  const [diagnosingId, setDiagnosingId] = useState<string | null>(null);
  const [copilotReply, setCopilotReply] = useState<string | null>(null);

  const handleAskCopilot = async (deploymentId: string, serviceName?: string) => {
    if (!connection) return;
    setDiagnosingId(deploymentId);
    try {
      const reply = await MobileApi.askAiCopilot(
        connection.url,
        connection.token,
        `Inspect deployment ${deploymentId}${serviceName ? ` for service ${serviceName}` : ''} and summarize its status or any failure logs.`
      );
      setCopilotReply(reply);
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : String(err);
      toast.error('Copilot Error', { description: msg });
    } finally {
      setDiagnosingId(null);
    }
  };

  if (!connection) {
    return (
      <View style={[styles.center, { backgroundColor: colors.background }]}>
        <Text style={[styles.title, { color: colors.text }]}>Not Connected</Text>
        <Text style={[styles.subtitle, { color: colors.textSecondary }]}>
          Configure instance settings to view deployments.
        </Text>
      </View>
    );
  }

  return (
    <View style={[styles.container, { backgroundColor: colors.background }]}>
      {isLoading ? (
        <ActivityIndicator style={{ marginTop: 24 }} color={colors.primary} />
      ) : isError && deployments.length === 0 ? (
        <ErrorState
          message={error instanceof Error ? error.message : 'Could not load deployments.'}
          onRetry={() => void refetch()}
        />
      ) : (
        <FlashList
          data={deployments}
          keyExtractor={(item) => item.id}
          refreshControl={
            <RefreshControl
              refreshing={isRefetching}
              onRefresh={() => {
                void refetch();
              }}
              tintColor={colors.primary}
            />
          }
          ListEmptyComponent={
            <EmptyState
              icon="rocket-launch-outline"
              title="No deployments yet"
              description="Deployment history will appear here once you ship a service."
            />
          }
          renderItem={({ item }) => {
            const status = formatStatus(item.status);
            const duration = formatDuration(item.durationSeconds);

            return (
              <View
                style={[
                  styles.card,
                  { backgroundColor: colors.surface, borderColor: colors.border },
                ]}
              >
                <View style={styles.cardHeader}>
                  <Text style={[styles.cardTitle, { color: colors.text }]}>
                    {item.serviceName || `Deploy ${item.id.slice(0, 8)}`}
                  </Text>
                  <View
                    style={[
                      styles.badge,
                      status.isSuccess && { backgroundColor: colors.successBackground },
                      status.isWarning && { backgroundColor: colors.warningBackground },
                      status.isDanger && { backgroundColor: colors.dangerBackground },
                    ]}
                  >
                    <Text
                      style={[
                        styles.badgeText,
                        status.isSuccess && { color: colors.success },
                        status.isWarning && { color: colors.warning },
                        status.isDanger && { color: colors.danger },
                      ]}
                    >
                      {status.label}
                    </Text>
                  </View>
                </View>
                <Text style={[styles.cardCommit, { color: colors.textSecondary }]}>
                  {item.commitMessage || item.commitHash || 'Manual deployment'}
                </Text>
                <View style={styles.metaRow}>
                  <Text style={[styles.metaText, { color: colors.textMuted }]}>
                    {item.branch || 'main'}
                  </Text>
                  <View style={styles.metaActions}>
                    {duration ? (
                      <Text style={[styles.metaText, { color: colors.textMuted }]}>{duration}</Text>
                    ) : null}
                    <Pressable
                      onPress={() => void handleAskCopilot(item.id, item.serviceName)}
                      disabled={diagnosingId === item.id}
                      style={[styles.aiBtn, { borderColor: colors.border }]}
                    >
                      <Text style={[styles.aiBtnText, { color: colors.primary }]}>
                        {diagnosingId === item.id ? 'Inspecting...' : 'Ask AI'}
                      </Text>
                    </Pressable>
                  </View>
                </View>
              </View>
            );
          }}
        />
      )}

      <AppSheet
        visible={copilotReply !== null}
        onClose={() => setCopilotReply(null)}
        title="Codedock Copilot"
        icon="robot-outline"
        showClose
      >
        <ScrollView style={{ maxHeight: 340 }}>
          <Text style={{ color: colors.text, fontSize: 14, lineHeight: 21 }}>{copilotReply}</Text>
        </ScrollView>
      </AppSheet>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    padding: 16,
  },
  center: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
    padding: 24,
  },
  title: {
    fontSize: 18,
    fontWeight: 'bold',
    marginBottom: 8,
  },
  subtitle: {
    fontSize: 14,
    textAlign: 'center',
  },
  card: {
    borderWidth: 1,
    borderRadius: 10,
    padding: 16,
    marginBottom: 12,
  },
  cardHeader: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: 6,
  },
  cardTitle: {
    fontSize: 15,
    fontWeight: '600',
  },
  cardCommit: {
    fontSize: 13,
    marginBottom: 8,
  },
  metaRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  metaActions: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  aiBtn: {
    borderWidth: 1,
    borderRadius: 6,
    paddingHorizontal: 8,
    paddingVertical: 3,
  },
  aiBtnText: {
    fontSize: 11,
    fontWeight: '600',
  },
  metaText: {
    fontSize: 12,
  },
  badge: {
    paddingHorizontal: 8,
    paddingVertical: 3,
    borderRadius: 12,
  },
  badgeText: {
    fontSize: 11,
    fontWeight: '600',
    textTransform: 'uppercase',
  },
});
