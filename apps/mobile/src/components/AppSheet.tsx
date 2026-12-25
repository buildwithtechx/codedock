import {
  BottomSheetBackdrop,
  type BottomSheetBackdropProps,
  BottomSheetModal,
  BottomSheetView,
  useBottomSheetSpringConfigs,
} from '@gorhom/bottom-sheet';
import type React from 'react';
import { useCallback, useEffect, useRef } from 'react';
import {
  Pressable,
  type StyleProp,
  StyleSheet,
  Text,
  useWindowDimensions,
  View,
  type ViewStyle,
} from 'react-native';
import { Icon } from '@/components/Icon';
import { useAppTheme } from '@/theme';

export interface AppSheetProps {
  visible?: boolean;
  onClose?: () => void;
  sheetRef?: React.RefObject<BottomSheetModal | null>;
  title?: string;
  subtitle?: string;
  icon?: string;
  iconColor?: string;
  showClose?: boolean;
  dismissOnBackdrop?: boolean;
  snapPoints?: string[];
  maxHeightRatio?: number;
  contentStyle?: StyleProp<ViewStyle>;
  footer?: React.ReactNode;
  children: React.ReactNode;
}

export function AppSheet({
  visible,
  onClose,
  sheetRef,
  title,
  subtitle,
  icon,
  iconColor,
  showClose = false,
  dismissOnBackdrop = true,
  snapPoints,
  maxHeightRatio = 0.88,
  contentStyle,
  footer,
  children,
}: AppSheetProps) {
  const { colors } = useAppTheme();
  const { height } = useWindowDimensions();
  const internalRef = useRef<BottomSheetModal>(null);
  const modalRef = sheetRef ?? internalRef;
  const presentedRef = useRef(false);

  const springConfigs = useBottomSheetSpringConfigs({
    damping: 38,
    stiffness: 460,
    mass: 0.75,
    overshootClamping: true,
  });

  useEffect(() => {
    if (visible === undefined) return;
    if (visible && !presentedRef.current) {
      presentedRef.current = true;
      modalRef.current?.present();
    } else if (!visible && presentedRef.current) {
      presentedRef.current = false;
      modalRef.current?.dismiss();
    }
  }, [visible, modalRef]);

  const handleDismiss = useCallback(() => {
    presentedRef.current = false;
    onClose?.();
  }, [onClose]);

  const renderBackdrop = useCallback(
    (props: BottomSheetBackdropProps) => (
      <BottomSheetBackdrop
        {...props}
        appearsOnIndex={0}
        disappearsOnIndex={-1}
        opacity={0.55}
        pressBehavior={dismissOnBackdrop ? 'close' : 'none'}
      />
    ),
    [dismissOnBackdrop]
  );

  const hasHeader = Boolean(title || subtitle || icon || showClose);
  const isDynamic = !snapPoints;

  const header = hasHeader ? (
    <View style={styles.header}>
      {showClose ? (
        <Pressable
          onPress={() => modalRef.current?.dismiss()}
          hitSlop={10}
          style={[styles.closeBtn, { backgroundColor: colors.surfaceSubtle }]}
          accessibilityRole="button"
          accessibilityLabel="Close"
        >
          <Icon name="close" size={18} color={colors.textSecondary} />
        </Pressable>
      ) : null}
      {icon ? (
        <View
          style={[
            styles.iconWrap,
            { backgroundColor: iconColor ? `${iconColor}20` : colors.primarySoft },
          ]}
        >
          <Icon name={icon} size={22} color={iconColor ?? colors.primary} />
        </View>
      ) : null}
      {title ? <Text style={[styles.title, { color: colors.text }]}>{title}</Text> : null}
      {subtitle ? (
        <Text style={[styles.subtitle, { color: colors.textSecondary }]}>{subtitle}</Text>
      ) : null}
    </View>
  ) : null;

  return (
    <BottomSheetModal
      ref={modalRef}
      index={0}
      snapPoints={snapPoints}
      animationConfigs={springConfigs}
      enableDynamicSizing={isDynamic}
      maxDynamicContentSize={Math.round(height * maxHeightRatio)}
      enablePanDownToClose={dismissOnBackdrop}
      backdropComponent={renderBackdrop}
      onDismiss={handleDismiss}
      backgroundStyle={[styles.background, { backgroundColor: colors.surface }]}
      handleIndicatorStyle={[styles.handle, { backgroundColor: colors.border }]}
    >
      {isDynamic ? (
        <BottomSheetView style={[styles.content, contentStyle]}>
          {header}
          {children}
          {footer ? <View style={styles.footer}>{footer}</View> : null}
        </BottomSheetView>
      ) : (
        <View style={[styles.fixedContent, contentStyle]}>
          {header}
          {children}
          {footer ? <View style={styles.footer}>{footer}</View> : null}
        </View>
      )}
    </BottomSheetModal>
  );
}

const styles = StyleSheet.create({
  background: { borderTopLeftRadius: 24, borderTopRightRadius: 24 },
  handle: { width: 40, height: 4 },
  content: { paddingHorizontal: 20, paddingBottom: 24 },
  fixedContent: { flex: 1, paddingHorizontal: 20, paddingBottom: 24 },
  header: { alignItems: 'center', paddingTop: 4, paddingBottom: 12 },
  closeBtn: {
    position: 'absolute',
    right: 0,
    top: 0,
    width: 32,
    height: 32,
    borderRadius: 16,
    alignItems: 'center',
    justifyContent: 'center',
  },
  iconWrap: {
    width: 48,
    height: 48,
    borderRadius: 24,
    alignItems: 'center',
    justifyContent: 'center',
    marginBottom: 10,
  },
  title: { fontSize: 18, fontWeight: '700', textAlign: 'center' },
  subtitle: { fontSize: 13, textAlign: 'center', marginTop: 4, lineHeight: 18 },
  footer: { marginTop: 16 },
});
