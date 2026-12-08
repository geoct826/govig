import { AccountPage } from "./page"
import { AccountModal, accountFormPaths } from "./forms/account-modal"

export const page = {
  path: "/govig/account",
  label: "Account",
  order: 60,
  nav: false,
  Page: AccountPage,
}

export const overlayPaths = new Set(accountFormPaths)

export const Dialog = AccountModal
