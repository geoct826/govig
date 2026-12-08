import { Link } from "expo-router"
import { marked, type MarkedToken, type Token } from "marked"
import type { ReactNode } from "react"
import { Platform, ScrollView, StyleSheet, Text } from "react-native"
import { H1, H2, H3, H4, H5, H6, XStack, YStack } from "tamagui"

import { cmsLink } from "@/lib/cms-link"

const headings = [H1, H2, H3, H4, H5, H6]
const ink = "#16183b"
const line = "#e0e4f2"
const styles = StyleSheet.create({
  body: { color: ink, fontSize: 16, lineHeight: 26 },
  strong: { fontWeight: "700" },
  em: { fontStyle: "italic" },
  del: { textDecorationLine: "line-through" },
  code: {
    fontFamily: Platform.select({ ios: "Menlo", default: "monospace" }),
    backgroundColor: "#f2f1fb",
  },
  link: { color: "#4635b5", textDecorationLine: "underline" },
})

function inline(tokens: Token[]): ReactNode {
  return tokens.map((entry, key) => {
    const token = entry as MarkedToken
    switch (token.type) {
      case "strong":
      case "em":
      case "del":
        return (
          <Text key={key} style={styles[token.type]}>
            {inline(token.tokens)}
          </Text>
        )
      case "codespan":
        return (
          <Text key={key} style={styles.code}>
            {token.text}
          </Text>
        )
      case "link": {
        const href = cmsLink(token.href)
        return href ? (
          <Link key={key} href={href} style={styles.link}>
            {inline(token.tokens)}
          </Link>
        ) : (
          inline(token.tokens)
        )
      }
      case "br":
        return "\n"
      case "paragraph":
        return inline(token.tokens)
      case "text":
        return token.tokens
          ? inline(token.tokens)
          : token.text.replace(/\n/g, " ")
      case "escape":
      case "image":
        return token.text
      default:
        return null
    }
  })
}

function blocks(tokens: Token[]): ReactNode {
  return tokens.map((entry, key) => {
    const token = entry as MarkedToken
    switch (token.type) {
      case "heading": {
        const Heading = headings[token.depth - 1]
        const size = token.depth < 3 ? 24 : 19
        return (
          <Heading
            key={key}
            color={ink}
            fontSize={size}
            fontWeight="800"
            lineHeight={Platform.OS === "web" ? `${size + 8}px` : size + 8}
          >
            {inline(token.tokens)}
          </Heading>
        )
      }
      case "paragraph":
      case "text":
        return (
          <Text key={key} style={styles.body}>
            {inline([token])}
          </Text>
        )
      case "list":
        return (
          <YStack key={key} role="list" gap={6}>
            {token.items.map((item, index) => (
              <XStack key={index} role="listitem" gap={10}>
                <Text
                  style={styles.body}
                  accessibilityElementsHidden={!item.task}
                >
                  {item.task
                    ? item.checked
                      ? "☑"
                      : "☐"
                    : token.ordered
                      ? `${Number(token.start) + index}.`
                      : "•"}
                </Text>
                <YStack flex={1} minWidth={0} gap={6}>
                  {blocks(item.tokens)}
                </YStack>
              </XStack>
            ))}
          </YStack>
        )
      case "code":
        return (
          <ScrollView
            key={key}
            horizontal
            style={styles.code}
            contentContainerStyle={{ padding: 12 }}
          >
            <Text style={[styles.body, styles.code]}>{token.text}</Text>
          </ScrollView>
        )
      case "blockquote":
        return (
          <YStack
            key={key}
            gap={8}
            borderLeftWidth={3}
            borderColor={line}
            paddingLeft={12}
          >
            {blocks(token.tokens)}
          </YStack>
        )
      case "hr":
        return <YStack key={key} borderBottomWidth={1} borderColor={line} />
      case "table":
        return (
          <ScrollView key={key} horizontal>
            <YStack>
              {[token.header, ...token.rows].map((row, index) => (
                <XStack key={index} borderBottomWidth={1} borderColor={line}>
                  {row.map((cell, column) => (
                    <YStack key={column} width={152} padding={8}>
                      <Text style={[styles.body, cell.header && styles.strong]}>
                        {inline(cell.tokens)}
                      </Text>
                    </YStack>
                  ))}
                </XStack>
              ))}
            </YStack>
          </ScrollView>
        )
      default:
        return null
    }
  })
}

export function CmsMarkdown({ body }: { body: string }) {
  return <YStack gap={12}>{blocks(marked.lexer(body))}</YStack>
}
