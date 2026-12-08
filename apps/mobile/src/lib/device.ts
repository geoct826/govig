import * as SecureStore from "expo-secure-store"
import { Platform } from "react-native"

const storageKey = "govig_device_id"
const deviceHeader = "X-Govig-Device-Id"

let memoryId = ""
let ensuring: Promise<string> | undefined

function apiURL() {
  return (
    process.env.EXPO_PUBLIC_API_URL || "http://localhost:8080/graphql"
  ).replace(/\/$/, "")
}

async function readStored(): Promise<string> {
  if (Platform.OS === "web") {
    try {
      return localStorage.getItem(storageKey) || ""
    } catch {
      return ""
    }
  }
  try {
    return (await SecureStore.getItemAsync(storageKey)) || ""
  } catch {
    return ""
  }
}

async function writeStored(id: string): Promise<void> {
  if (Platform.OS === "web") {
    try {
      localStorage.setItem(storageKey, id)
    } catch {
      /* ignore */
    }
    return
  }
  try {
    await SecureStore.setItemAsync(storageKey, id)
  } catch {
    /* ignore */
  }
}

export function deviceIdHeader(id: string): Record<string, string> {
  return id ? { [deviceHeader]: id } : {}
}

export async function getStoredDeviceId(): Promise<string> {
  if (!memoryId) {
    const stored = await readStored()
    if (/^[a-f0-9]{32}$/.test(stored)) memoryId ||= stored
  }
  return memoryId
}

export async function ensureDeviceId(rejectedId = ""): Promise<string> {
  if (ensuring) return ensuring
  ensuring = (async () => {
    const stored = await getStoredDeviceId()
    if (stored && stored !== rejectedId) return stored
    const response = await fetch(apiURL(), {
      method: "POST",
      credentials: "omit",
      headers: {
        "Content-Type": "application/json",
        ...deviceIdHeader(stored),
      },
      body: JSON.stringify({
        operationName: "DeviceRegister",
        query: "mutation DeviceRegister { deviceRegister { id } }",
      }),
    })
    if (!response.ok) {
      throw new Error("Could not register this device.")
    }
    const result = (await response.json()) as {
      data?: { deviceRegister?: { id?: string } }
      errors?: { message: string }[]
    }
    const id = result.data?.deviceRegister?.id || ""
    if (!/^[a-f0-9]{32}$/.test(id)) {
      throw new Error(
        result.errors?.[0]?.message || "Could not register this device."
      )
    }
    memoryId = id
    await writeStored(id)
    return id
  })()
  try {
    return await ensuring
  } finally {
    ensuring = undefined
  }
}
