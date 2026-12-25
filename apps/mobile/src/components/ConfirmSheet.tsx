import type { BottomSheetModal } from '@gorhom/bottom-sheet';
import type React from 'react';
import { ActivityIndicator, Pressable, StyleSheet, Text, View } from 'react-native';
import { AppSheet } from '@/components/AppSheet';
import { useAppTheme } from '@/theme';

export interface ConfirmSheetProps {
  sheetRef: React.RefObject<BottomSheetModal | null>;
  title: string;
  description: string;
  confirmLabel?: string;
  cancelLabel?: string;
  destructive?: boolean;
  icon?: string;
  loading?: boolean;
  onConfirm: () => void | Promise<void>;
}

export function ConfirmSheet({
  sheetRef,
  title,
  description,
  confirmLabel = 'Confirm',
  cancelLabel = 'Cancel',
  destructive = false,
  icon = 'alert-circle-outline',
  loading = false,
  onConfirm,
}: ConfirmSheetProps) {
  const { colors } = useAppTheme();
  const accent = destructive ? colors.danger : colors.primary;

  const handleConfirm = async () => {
    sheetRef.current?.dismiss();
    await onConfirm();
  };

  return (
    <AppSheet
      sheetRef={sheetRef}
      title={title}
      subtitle={description}
      icon={icon}
      iconColor={accent}
    >
      <View style={styles.row}>
        <Pressable
          style={[
            styles.btn,
            { backgroundColor: colors.surfaceSubtle, borderColor: colors.border, borderWidth: 1 },
          ]}
          disabled={loading}
          onPress={() => sheetRef.current?.dismiss()}
        >
          <Text style={[styles.btnText, { color: colors.text }]}>{cancelLabel}</Text>
        </Pressable>
        <Pressable
          style={[styles.btn, { backgroundColor: accent }]}
          disabled={loading}
          onPress={() => void handleConfirm()}
        >
          {loading ? (
            <ActivityIndicator color="#FFFFFF" size="small" />
          ) : (
            <Text style={[styles.btnText, { color: '#FFFFFF' }]}>{confirmLabel}</Text>
          )}
        </Pressable>
      </View>
    </AppSheet>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', gap: 12, marginTop: 8 },
  btn: {
    flex: 1,
    borderRadius: 10,
    paddingVertical: 13,
    alignItems: 'center',
    justifyContent: 'center',
  },
  btnText: { fontSize: 14, fontWeight: '600' },
});
