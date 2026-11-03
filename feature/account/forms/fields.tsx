import { Field } from "./account-form"
import { accountCopy } from "./copy"

export function EmailField({ defaultValue }: { defaultValue?: string }) {
  return (
    <Field
      label={accountCopy.email}
      name="email"
      type="email"
      autoComplete="email"
      required
      defaultValue={defaultValue}
    />
  )
}

export function PasswordField({
  label = accountCopy.password,
  name = "password",
  autoComplete,
  defaultValue,
}: {
  label?: string
  name?: string
  autoComplete: "current-password" | "new-password"
  defaultValue?: string
}) {
  return (
    <Field
      label={label}
      name={name}
      type="password"
      autoComplete={autoComplete}
      required
      defaultValue={defaultValue}
    />
  )
}

export function NameFields({
  defaultFirst,
  defaultLast,
}: {
  defaultFirst?: string
  defaultLast?: string
}) {
  return (
    <>
      <Field
        label={accountCopy.firstName}
        name="firstName"
        autoComplete="given-name"
        required
        defaultValue={defaultFirst}
      />
      <Field
        label={accountCopy.lastName}
        name="lastName"
        autoComplete="family-name"
        required
        defaultValue={defaultLast}
      />
    </>
  )
}
