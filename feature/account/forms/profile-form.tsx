import type { ReactNode } from "react"
import { useState } from "react"
import { useMutation, useQuery } from "urql"

import {
  AccountCard,
  AccountLinks,
  formValues,
} from "./account-form"
import {
  captureAdminUserId,
  clearAdminPerson,
  peekAdminPerson,
  stashAdminPerson,
  type AdminPersonTarget,
} from "./admin-target"
import { accountCopy } from "./copy"
import { NameFields } from "./fields"
import { SignOutButton } from "./sign-out-button"
import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import {
  PermAdmin,
  scopeAllows,
  sessionScopesQuery,
} from "@/lib/scopes"
import { refreshAccount } from "@/lib/session"
import {
  passwordForget,
  personQuery,
  personUpdate,
} from "./operations"

function ProfileNotice({
  onClose,
  children,
}: {
  onClose?: () => void
  children: ReactNode
}) {
  return (
    <AccountCard
      title={accountCopy.profile.title}
      description={accountCopy.profile.description}
      onClose={onClose}
    >
      {children}
    </AccountCard>
  )
}

export function ProfileForm({ onClose }: { onClose?: () => void }) {
  const adminUserId = useState(() =>
    captureAdminUserId(window.location.pathname)
  )[0]
  const stashed = adminUserId ? peekAdminPerson() : null
  const adminTarget =
    stashed && stashed.userId === adminUserId ? stashed : null

  if (adminUserId) {
    if (!adminTarget) {
      return (
        <ProfileNotice onClose={onClose}>
          <FormMessage tone="error">
            {accountCopy.profile.adminMissing}
          </FormMessage>
          <AccountLinks
            links={[{ href: "/govig/accounts", label: accountCopy.profile.accounts }]}
          />
        </ProfileNotice>
      )
    }
    return (
      <AdminProfileEditor
        person={adminTarget}
        onClose={() => {
          clearAdminPerson()
          onClose?.()
        }}
      />
    )
  }

  return <SelfProfileForm onClose={onClose} />
}

function SelfProfileForm({ onClose }: { onClose?: () => void }) {
  const [result] = useQuery({ query: personQuery })
  const person = result.data?.person

  if (result.error) {
    return (
      <ProfileNotice onClose={onClose}>
        <FormMessage tone="error">{requestError(result.error)}</FormMessage>
      </ProfileNotice>
    )
  }
  if (!person) {
    return (
      <ProfileNotice onClose={onClose}>
        <FormMessage tone="muted">{accountCopy.contacting}</FormMessage>
      </ProfileNotice>
    )
  }

  return (
    <ProfileEditor
      email={person.email}
      first={person.firstName}
      last={person.lastName}
      onClose={onClose}
    />
  )
}

function ProfileEditor({
  email,
  first,
  last,
  onClose,
}: {
  email: string
  first: string
  last: string
  onClose?: () => void
}) {
  const [nameResult, update] = useMutation(personUpdate)

  return (
    <AccountCard
      title={accountCopy.profile.title}
      description={accountCopy.profile.description}
      onClose={onClose}
    >
      <form
        className="flex flex-col gap-3"
        onSubmit={(event) => {
          const value = formValues(event)
          void update({
            input: {
              firstName: value("firstName"),
              lastName: value("lastName"),
            },
          }).then((res) => {
            if (res.data?.personUpdate) refreshAccount()
          })
        }}
      >
        <FormMessage>{email}</FormMessage>
        <AccountLinks
          links={[
            { href: "/govig/account/change-email", label: accountCopy.profile.changeEmail },
            {
              href: "/govig/account/change-password",
              label: accountCopy.profile.changePassword,
            },
          ]}
        />
        <NameFields defaultFirst={first} defaultLast={last} />
        {requestError(nameResult.error) ? (
          <FormMessage tone="error">{requestError(nameResult.error)}</FormMessage>
        ) : null}
        {nameResult.data?.personUpdate ? (
          <FormMessage>{accountCopy.saved}</FormMessage>
        ) : null}
        <Button type="submit" disabled={nameResult.fetching}>
          {accountCopy.profile.submit}
        </Button>
      </form>
      <SignOutButton onClose={onClose} />
    </AccountCard>
  )
}

function AdminProfileEditor({
  person,
  onClose,
}: {
  person: AdminPersonTarget
  onClose?: () => void
}) {
  const [target, setTarget] = useState(person)
  const [scopesResult] = useQuery({ query: sessionScopesQuery })
  const scopes = scopesResult.data?.session?.scopes
  const canPersonAdmin = scopeAllows(scopes, "person", PermAdmin)
  const canScopeAdmin = scopeAllows(scopes, "scope", PermAdmin)
  const [nameResult, update] = useMutation(personUpdate)
  const [forgetResult, forget] = useMutation(passwordForget)
  const title =
    [target.firstName, target.lastName]
      .map((part) => part.trim())
      .filter(Boolean)
      .join(" ") || target.email
  const links = [
    ...(canPersonAdmin
      ? [
          {
            href: `/govig/account/change-email#userId=${target.userId}`,
            label: accountCopy.profile.changeEmail,
          },
        ]
      : []),
    ...(canScopeAdmin
      ? [
          {
            href: `/govig/account/edit-scope#userId=${target.userId}`,
            label: accountCopy.profile.editScope,
          },
        ]
      : []),
  ]

  return (
    <AccountCard title={title} description={target.email} onClose={onClose}>
      {links.length > 0 ? <AccountLinks links={links} /> : null}
      {canPersonAdmin ? (
        <form
          className="flex flex-col gap-3"
          onSubmit={(event) => {
            const value = formValues(event)
            void update({
              input: {
                userId: target.userId,
                firstName: value("firstName"),
                lastName: value("lastName"),
              },
            }).then((res) => {
              if (!res.data?.personUpdate) return
              const next = {
                ...target,
                firstName: value("firstName"),
                lastName: value("lastName"),
              }
              setTarget(next)
              stashAdminPerson(next)
            })
          }}
        >
          <NameFields
            defaultFirst={target.firstName}
            defaultLast={target.lastName}
          />
          {requestError(nameResult.error) ? (
            <FormMessage tone="error">
              {requestError(nameResult.error)}
            </FormMessage>
          ) : null}
          {nameResult.data?.personUpdate ? (
            <FormMessage>{accountCopy.saved}</FormMessage>
          ) : null}
          <Button type="submit" disabled={nameResult.fetching}>
            {accountCopy.profile.submit}
          </Button>
        </form>
      ) : null}
      {canPersonAdmin ? (
        <div className="flex flex-col gap-2">
          <Button
            type="button"
            variant="outline"
            disabled={forgetResult.fetching}
            onClick={() => {
              if (
                !window.confirm(
                  "Send a password reset mail to this person?"
                )
              ) {
                return
              }
              void forget({ input: { userId: target.userId } })
            }}
          >
            {accountCopy.profile.sendPasswordReset}
          </Button>
          {requestError(forgetResult.error) ? (
            <FormMessage tone="error">
              {requestError(forgetResult.error)}
            </FormMessage>
          ) : null}
          {forgetResult.data?.passwordForget ? (
            <FormMessage>{accountCopy.profile.resetAccepted}</FormMessage>
          ) : null}
        </div>
      ) : null}
      {!canPersonAdmin && !canScopeAdmin ? (
        <FormMessage tone="error">action not allowed</FormMessage>
      ) : null}
    </AccountCard>
  )
}
