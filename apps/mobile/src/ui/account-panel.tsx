import { useFocusEffect } from "expo-router"
import { useCallback, useId, type ComponentProps, type ReactNode } from "react"
import { KeyboardAvoidingView, Platform, ScrollView } from "react-native"
import { SafeAreaView } from "react-native-safe-area-context"
import {
  Button,
  H1,
  Input,
  Label,
  Paragraph,
  Text,
  XStack,
  YStack,
  styled,
} from "tamagui"

import { closeAccountModal } from "@/lib/account-nav"

const ink = "#16183b"
const violet = "#4635b5"

export const AccountAction = styled(Button, {
  backgroundColor: violet,
  color: "#fff",
  fontWeight: "700",
  minHeight: 48,
  borderRadius: 24,
})

export const AccountLink = styled(Button, {
  backgroundColor: "transparent",
  color: violet,
  fontWeight: "700",
  minHeight: 44,
  borderRadius: 22,
})

export function AccountField({
  label,
  id,
  ...props
}: ComponentProps<typeof Input> & { label: string; id: string }) {
  return (
    <YStack gap={6}>
      <Label id={`${id}-label`} htmlFor={id} color={ink} fontWeight="600">
        {label}
      </Label>
      <Input
        id={id}
        aria-labelledby={`${id}-label`}
        minHeight={48}
        paddingHorizontal={14}
        fontSize={16}
        borderWidth={1}
        borderColor="#ccd1e4"
        borderRadius={12}
        color={ink}
        {...props}
      />
    </YStack>
  )
}

export function AccountError({ children }: { children: string }) {
  return children ? (
    <Paragraph color="#a52849" fontSize={15} role="alert">
      {children}
    </Paragraph>
  ) : null
}

export function AccountPanel({
  title,
  description,
  children,
}: {
  title: string
  description?: string
  children: ReactNode
}) {
  const titleId = useId()
  useFocusEffect(
    useCallback(() => {
      if (Platform.OS !== "web") return
      const onKeyDown = (event: KeyboardEvent) => {
        if (event.key === "Escape") {
          event.preventDefault()
          closeAccountModal()
        }
      }
      document.addEventListener("keydown", onKeyDown)
      return () => document.removeEventListener("keydown", onKeyDown)
    }, [])
  )

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: "#f2f1fb" }}>
      <KeyboardAvoidingView
        style={{ flex: 1 }}
        behavior={Platform.OS === "ios" ? "padding" : undefined}
      >
        <ScrollView
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={{
            flexGrow: 1,
            padding: 16,
            justifyContent: "center",
          }}
        >
          <YStack
            role="dialog"
            aria-modal
            aria-labelledby={titleId}
            width="100%"
            maxWidth={440}
            alignSelf="center"
            borderWidth={1}
            borderColor="#deddf2"
            borderTopWidth={5}
            borderTopColor={violet}
            borderRadius={20}
            padding={24}
            gap={20}
            backgroundColor="#fff"
          >
            <YStack gap={8}>
              <XStack
                alignItems="center"
                justifyContent="space-between"
                gap={8}
              >
                <H1
                  id={titleId}
                  flex={1}
                  fontSize={29}
                  fontWeight="800"
                  letterSpacing={-0.75}
                  color={ink}
                >
                  {title}
                </H1>
                <Button
                  aria-label="Close account"
                  alignSelf="flex-start"
                  width={44}
                  height={44}
                  padding={0}
                  borderRadius={12}
                  backgroundColor="#f3f2fa"
                  onPress={closeAccountModal}
                >
                  <Text aria-hidden color={ink} fontSize={24}>
                    ×
                  </Text>
                </Button>
              </XStack>
              {description ? (
                <Paragraph
                  color="#555d79"
                  fontSize={16}
                  lineHeight={Platform.OS === "web" ? "24px" : 24}
                >
                  {description}
                </Paragraph>
              ) : null}
            </YStack>
            {children}
          </YStack>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  )
}
