import { router, type Href } from "expo-router"

let returnPath: Href = "/"
let signInDestination: Href | undefined

export function openAccountModal(signedIn: boolean, from: Href) {
  signInDestination = undefined
  returnPath = from
  router.push(signedIn ? "/account/profile" : "/account/sign-in")
}

export function openProtectedSignIn(destination: Href) {
  returnPath = "/"
  signInDestination = destination
  router.replace("/account/sign-in")
}

export function resetAccountNavigation() {
  returnPath = "/"
  signInDestination = undefined
}

export function closeAccountModal() {
  const destination = returnPath
  resetAccountNavigation()
  router.dismissTo(destination)
}

export function finishAccountSignIn() {
  const destination = signInDestination ?? returnPath
  resetAccountNavigation()
  router.dismissTo(destination)
}

export function goHomeAfterSignOut() {
  resetAccountNavigation()
  router.dismissTo("/")
}
