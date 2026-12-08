import { router, type Href } from "expo-router"
import { Linking, Platform } from "react-native"
import { Button, H1, H2, Paragraph, Text, XStack, YStack } from "tamagui"

import { CmsMarkdown } from "./cms-markdown"

const ink = "#16183b"
const muted = "#555d79"
const violet = "#4635b5"
const line = "#e0e4f2"

export type CmsBlock = {
  id: string
  kind: string
  sortOrder: number
  propsJson: string
}

type HeroLink = { label?: string; href?: string }

function readProps<T>(raw: string): T | null {
  try {
    return JSON.parse(raw) as T
  } catch {
    return null
  }
}

function lineHeight(pixels: number) {
  return Platform.OS === "web" ? `${pixels}px` : pixels
}

function openCmsHref(href: string) {
  const value = href.trim()
  if (!value) return
  if (value.startsWith("#")) {
    // Same-page hash anchors are a follow-up; ignore for now.
    return
  }
  if (value.startsWith("/")) {
    router.push(value as Href)
    return
  }
  void Linking.openURL(value)
}

function BlockView({ block }: { block: CmsBlock }) {
  const kind = block.kind.toLowerCase()
  if (kind === "markdown") {
    const props = readProps<{ body?: string }>(block.propsJson)
    if (!props?.body) return null
    return <CmsMarkdown body={props.body} />
  }
  if (kind === "list") {
    const props = readProps<{ title?: string; items?: string[] }>(block.propsJson)
    if (!props?.items?.length) return null
    return (
      <YStack gap={12}>
        {props.title ? (
          <H2 color={ink} fontSize={24} fontWeight="800" letterSpacing={-0.5}>
            {props.title}
          </H2>
        ) : null}
        <YStack gap={8}>
          {props.items.map((item) => (
            <XStack key={item} gap={10} alignItems="flex-start">
              <Text color={violet} fontSize={16} lineHeight={lineHeight(24)}>
                •
              </Text>
              <Paragraph
                flex={1}
                color={ink}
                fontSize={16}
                lineHeight={lineHeight(24)}
              >
                {item}
              </Paragraph>
            </XStack>
          ))}
        </YStack>
      </YStack>
    )
  }
  if (kind === "steps") {
    const props = readProps<{ title?: string; steps?: string[] }>(block.propsJson)
    if (!props?.steps?.length) return null
    return (
      <YStack gap={12}>
        {props.title ? (
          <H2 color={ink} fontSize={24} fontWeight="800" letterSpacing={-0.5}>
            {props.title}
          </H2>
        ) : null}
        <YStack gap={10}>
          {props.steps.map((step, index) => (
            <XStack key={step} gap={12} alignItems="flex-start">
              <Text
                color={violet}
                fontSize={16}
                fontWeight="700"
                lineHeight={lineHeight(24)}
              >
                {index + 1}.
              </Text>
              <Paragraph
                flex={1}
                color={ink}
                fontSize={16}
                lineHeight={lineHeight(24)}
              >
                {step}
              </Paragraph>
            </XStack>
          ))}
        </YStack>
      </YStack>
    )
  }
  if (kind === "hero") {
    const props = readProps<{
      headline?: string
      tagline?: string
      primary?: HeroLink
      secondary?: HeroLink
    }>(block.propsJson)
    if (!props?.headline) return null
    return (
      <YStack
        gap={16}
        paddingVertical={28}
        paddingHorizontal={4}
        borderBottomWidth={1}
        borderColor={line}
      >
        <H1
          color={ink}
          fontSize={40}
          fontWeight="800"
          letterSpacing={-1.4}
          lineHeight={lineHeight(46)}
        >
          {props.headline}
        </H1>
        {props.tagline ? (
          <Paragraph color={muted} fontSize={17} lineHeight={lineHeight(26)}>
            {props.tagline}
          </Paragraph>
        ) : null}
        <XStack gap={12} flexWrap="wrap">
          {props.primary?.label && props.primary.href ? (
            <Button
              minHeight={46}
              borderRadius={24}
              paddingHorizontal={20}
              backgroundColor={violet}
              color="#fff"
              fontWeight="700"
              onPress={() => openCmsHref(props.primary!.href!)}
            >
              {props.primary.label}
            </Button>
          ) : null}
          {props.secondary?.label && props.secondary.href ? (
            <Button
              minHeight={46}
              borderRadius={24}
              paddingHorizontal={20}
              backgroundColor="transparent"
              borderWidth={1}
              borderColor={line}
              color={ink}
              fontWeight="700"
              onPress={() => openCmsHref(props.secondary!.href!)}
            >
              {props.secondary.label}
            </Button>
          ) : null}
        </XStack>
      </YStack>
    )
  }
  if (kind === "cta") {
    const props = readProps<{ title?: string; label?: string; href?: string }>(
      block.propsJson,
    )
    if (!props?.title || !props.label || !props.href) return null
    return (
      <YStack
        gap={14}
        padding={20}
        borderWidth={1}
        borderColor={line}
        borderRadius={16}
        backgroundColor="#f9f8ff"
      >
        <H2 color={ink} fontSize={24} fontWeight="800" letterSpacing={-0.5}>
          {props.title}
        </H2>
        <Button
          alignSelf="flex-start"
          minHeight={46}
          borderRadius={24}
          paddingHorizontal={20}
          backgroundColor={violet}
          color="#fff"
          fontWeight="700"
          onPress={() => openCmsHref(props.href!)}
        >
          {props.label}
        </Button>
      </YStack>
    )
  }
  return null
}

export function CmsBlocks({
  title,
  lead,
  blocks,
  empty,
}: {
  title?: string
  lead?: string
  blocks: CmsBlock[]
  empty?: boolean
}) {
  if (empty) {
    return (
      <YStack gap={12} paddingVertical={24}>
        <H1 color={ink} fontSize={32} fontWeight="800" letterSpacing={-0.8}>
          Govig
        </H1>
        <Paragraph color={muted} fontSize={16} lineHeight={lineHeight(24)}>
          No published pages yet. Run `govig seed-pages` while the API is
          running.
        </Paragraph>
      </YStack>
    )
  }

  const hasHero = blocks.some((block) => block.kind.toLowerCase() === "hero")
  const ordered = [...blocks].sort((a, b) => a.sortOrder - b.sortOrder)

  return (
    <YStack gap={28} paddingVertical={8} width="100%">
      {!hasHero && title ? (
        <YStack gap={8}>
          <H1 color={ink} fontSize={32} fontWeight="800" letterSpacing={-0.8}>
            {title}
          </H1>
          {lead ? (
            <Paragraph color={muted} fontSize={17} lineHeight={lineHeight(26)}>
              {lead}
            </Paragraph>
          ) : null}
        </YStack>
      ) : null}
      {ordered.map((block) => (
        <BlockView key={block.id} block={block} />
      ))}
    </YStack>
  )
}
