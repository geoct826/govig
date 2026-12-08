import type { ReactNode } from "react"

function DocLink({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a
      href={href}
      className="font-medium text-foreground underline decoration-plan/50 underline-offset-4 hover:decoration-plan"
    >
      {children}
    </a>
  )
}

const sections = [
  {
    title: "Register",
    body: "Create an account with an email address, a first name, a last name, and a password. There is no username. Govig sends a confirmation link that lasts 24 hours. Open the link and enter that password to verify the address and sign in. You can request the link again, or cancel an unfinished registration. If the address already has an account, the mail says so and does not create a second one. If an invite already waits for that address, the mail continues that invite.",
  },
  {
    title: "Sign in",
    body: "Sign in with the email and password. An unknown address, a wrong password, and an address that is not yet confirmed look the same. An unconfirmed address does not sign in. If a confirmation still waits, Govig may mail a reminder. If that link expired, the mail says so.",
  },
  {
    title: "Invite",
    body: "A signed-in person with permission can invite an email address. The invited person receives a link that lasts 7 days, then chooses a name and password. That opens a session and marks the address verified. An address that already has an account is not invited again. The person who sends the invite never sees the link.",
  },
  {
    title: "Password",
    body: "Forgot password mails a reset link to a confirmed address. The link lasts 30 minutes. Choosing a new password signs out every other session and signs this one in. An address that was never confirmed gets no reset mail. While signed in, you can change the password with the current one and choose whether other sessions stay signed in.",
  },
  {
    title: "Email address",
    body: "Change the address while signed in. Enter your password. Govig mails the new address a link that lasts 24 hours. Confirm it with the account password. Govig stores the new address, mails the old address that the address changed, signs out every other session, and signs this one in. You stay the same person. The screen tells you to check the inbox. It does not say whether the new address was free.",
  },
  {
    title: "Profile",
    body: "While signed in, open Profile to change your name. Use Change email and Change password from that screen when you need them.",
  },
  {
    title: "Sessions",
    body: "The access token lasts 5 minutes and stays in the browser tab. A refresh cookie lasts 7 days and is sent only to the API. A person may hold 5 sessions. The next sign-in drops the oldest. Sign out ends this device. Signing out everywhere ends every session. Other tabs in this browser drop the access token immediately. Another device keeps its token until those 5 minutes end.",
  },
  {
    title: "Accounts admin",
    body: "People with person Read or higher open Accounts from the sidebar Admin section at /govig/accounts. Read lists accounts in a table. Write invites. Person Admin opens Edit on a row to reuse the profile dialog for that person (name, email, password reset). Scope Admin opens Edit scopes from that dialog.",
  },
]

const links = [
  {
    name: "Confirm registration",
    lasts: "24 hours",
    does: "Proves the mailbox and signs you in with the registration password.",
  },
  {
    name: "Accept an invite",
    lasts: "7 days",
    does: "Sets the name and password, proves the mailbox, and signs you in.",
  },
  {
    name: "Reset a password",
    lasts: "30 minutes",
    does: "Replaces the password, signs out other sessions, and signs you in.",
  },
  {
    name: "Confirm a new email",
    lasts: "24 hours",
    does: "Stores the new address after you enter the account password on the mailed link, then tells the old address.",
  },
]

const mails = [
  "Registration confirmation",
  "Resend confirmation",
  "Invite",
  "Password reset",
  "Confirm email change",
  "Notice to the old address after an email change",
]

export function AccountPage() {
  return (
    <article className="mx-auto flex w-full max-w-3xl flex-col gap-10">
      <header className="flex flex-col gap-3 border-b border-plan/30 pb-6">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Account
        </h1>
        <p className="max-w-prose text-base leading-7 text-plan">
          Account is the feature that proves an email address and keeps a
          session. Sign-in uses the email and a password. The person stays the
          same person if the address later changes. A session starts only after
          the mailbox is proved.
        </p>
      </header>
      {sections.map((section) => (
        <section key={section.title} className="flex flex-col gap-3">
          <h2 className="font-heading text-xl font-semibold tracking-tight">
            {section.title}
          </h2>
          <p className="max-w-prose text-sm leading-7">{section.body}</p>
        </section>
      ))}
      <section className="flex flex-col gap-3">
        <h2 className="font-heading text-xl font-semibold tracking-tight">
          Mailed links
        </h2>
        <p className="max-w-prose text-sm leading-7">
          Each message is one job. The token rides in the address fragment, so
          it is not sent to the server on the first click. Five wrong secrets in
          30 minutes lock that link. A newer message does not clear the count.
        </p>
        <div className="overflow-hidden rounded-sm border border-plan/35">
          <table className="w-full text-left text-sm">
            <thead className="bg-plan/10 font-mono text-[10px] tracking-[0.12em] text-plan uppercase">
              <tr>
                <th className="px-3 py-2 font-medium">Link</th>
                <th className="px-3 py-2 font-medium">Lasts</th>
                <th className="px-3 py-2 font-medium">What it does</th>
              </tr>
            </thead>
            <tbody>
              {links.map((link) => (
                <tr key={link.name} className="border-t border-plan/25">
                  <th className="px-3 py-2 text-left font-medium">
                    {link.name}
                  </th>
                  <td className="px-3 py-2 whitespace-nowrap">{link.lasts}</td>
                  <td className="px-3 py-2">{link.does}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
      <section className="flex flex-col gap-3">
        <h2 className="font-heading text-xl font-semibold tracking-tight">
          Emails this feature sends
        </h2>
        <ul className="list-disc space-y-1 pl-5 text-sm leading-7 marker:text-plan">
          {mails.map((name) => (
            <li key={name}>{name}</li>
          ))}
        </ul>
      </section>
      <section className="flex flex-col gap-3">
        <h2 className="font-heading text-xl font-semibold tracking-tight">
          Related
        </h2>
        <p className="text-sm leading-7">
          <DocLink href="/get-started">Get started</DocLink>
          {" · "}
          <DocLink href="/">Govig</DocLink>
        </p>
      </section>
    </article>
  )
}
