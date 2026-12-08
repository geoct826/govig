/* eslint-disable */
import * as types from './graphql';
import type { TypedDocumentNode as DocumentNode } from '@graphql-typed-document-node/core';

/**
 * Map of all GraphQL operations in the project.
 *
 * This map has several performance disadvantages:
 * 1. It is not tree-shakeable, so it will include all operations in the project.
 * 2. It is not minifiable, so the string of a GraphQL query will be multiple times inside the bundle.
 * 3. It does not support dead code elimination, so it will add unused operations.
 *
 * Therefore it is highly recommended to use the babel or swc plugin for production.
 * Learn more about it here: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client#reducing-bundle-size
 */
type Documents = {
    "\n  query DeviceMintLimitStatus {\n    deviceMintLimitStatus {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n": typeof types.DeviceMintLimitStatusDocument,
    "\n  mutation DeviceMintLimitOverrideSet($limit: Int!) {\n    deviceMintLimitOverrideSet(limit: $limit) {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n": typeof types.DeviceMintLimitOverrideSetDocument,
    "\n  mutation DeviceMintLimitOverrideClear {\n    deviceMintLimitOverrideClear {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n": typeof types.DeviceMintLimitOverrideClearDocument,
    "\n  query AdminPersons($limit: Int, $cursor: String) {\n    persons(limit: $limit, cursor: $cursor) {\n      items {\n        email\n        firstName\n        lastName\n        validated\n        userId\n        scopes {\n          model\n          permission\n        }\n      }\n      nextCursor\n    }\n  }\n": typeof types.AdminPersonsDocument,
    "\n  mutation AdminPersonInvite($input: PersonInviteInput!) {\n    personInvite(input: $input) {\n      accepted\n    }\n  }\n": typeof types.AdminPersonInviteDocument,
    "\n  mutation AdminPersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n      email\n      validated\n      userId\n    }\n  }\n": typeof types.AdminPersonUpdateDocument,
    "\n  mutation AdminEmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n": typeof types.AdminEmailChangeDocument,
    "\n  mutation AdminPasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n": typeof types.AdminPasswordForgetDocument,
    "\n  mutation AdminScopeCreate($input: ScopeInput!) {\n    scopeCreate(input: $input) {\n      userId\n      model\n      permission\n    }\n  }\n": typeof types.AdminScopeCreateDocument,
    "\n  query Person {\n    person {\n      email\n      firstName\n      lastName\n    }\n  }\n": typeof types.PersonDocument,
    "\n  query EmailVerification($token: String!) {\n    emailVerification(token: $token)\n  }\n": typeof types.EmailVerificationDocument,
    "\n  query EmailChangeLink($token: String!) {\n    emailChangeLink(token: $token)\n  }\n": typeof types.EmailChangeLinkDocument,
    "\n  mutation SessionLogin($input: SessionInput!) {\n    sessionLogin(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": typeof types.SessionLoginDocument,
    "\n  mutation SessionDelete($refreshToken: String) {\n    sessionDelete(refreshToken: $refreshToken)\n  }\n": typeof types.SessionDeleteDocument,
    "\n  mutation PersonRegister($input: PersonRegisterInput!) {\n    personRegister(input: $input) {\n      accepted\n    }\n  }\n": typeof types.PersonRegisterDocument,
    "\n  mutation PersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n    }\n  }\n": typeof types.PersonUpdateDocument,
    "\n  mutation EmailVerify($input: EmailVerifyInput!) {\n    emailVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": typeof types.EmailVerifyDocument,
    "\n  mutation PersonRegisterRestart($input: RegisterRestartInput!) {\n    personRegisterRestart(input: $input) {\n      accepted\n    }\n  }\n": typeof types.PersonRegisterRestartDocument,
    "\n  mutation EmailVerificationResend($input: EmailInput!) {\n    emailVerificationResend(input: $input) {\n      accepted\n    }\n  }\n": typeof types.EmailVerificationResendDocument,
    "\n  mutation EmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n": typeof types.EmailChangeDocument,
    "\n  mutation EmailChangeVerify($input: EmailChangeVerifyInput!) {\n    emailChangeVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": typeof types.EmailChangeVerifyDocument,
    "\n  mutation PasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n": typeof types.PasswordForgetDocument,
    "\n  mutation PasswordChange($input: PasswordChangeInput!) {\n    passwordChange(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": typeof types.PasswordChangeDocument,
    "\n  mutation PasswordReset($input: PasswordResetInput!) {\n    passwordReset(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": typeof types.PasswordResetDocument,
    "\n  mutation InviteAccept($input: InviteAcceptInput!) {\n    inviteAccept(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": typeof types.InviteAcceptDocument,
    "\n  query Jobs($cursor: String) {\n    jobs(cursor: $cursor) {\n      nextCursor\n      items {\n        id\n        kind\n        queue\n        status\n        outcome\n        createdAt\n        updatedAt\n        parentId\n        retryId\n        requestedBy\n        label\n        canRetry\n        attempts {\n          retry\n          startedAt\n          finishedAt\n          outcome\n        }\n      }\n    }\n  }\n": typeof types.JobsDocument,
    "\n  mutation JobRetry($id: ID!) {\n    jobRetry(id: $id) {\n      id\n      status\n    }\n  }\n": typeof types.JobRetryDocument,
    "\n  query SitePage($slug: String!) {\n    sitePage(slug: $slug) {\n      page {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      blocks {\n        id\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n    }\n  }\n": typeof types.SitePageDocument,
    "\n  query SitePagesNav {\n    sitePagesNav {\n      slug\n      title\n      path\n      sortOrder\n    }\n  }\n": typeof types.SitePagesNavDocument,
    "\n  query Pages($limit: Int, $cursor: String) {\n    pages(limit: $limit, cursor: $cursor) {\n      items {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      nextCursor\n    }\n  }\n": typeof types.PagesDocument,
    "\n  query PageBlocks($pageId: String!, $cursor: String, $unpublished: Boolean) {\n    pageBlocks(pageId: $pageId, cursor: $cursor, unpublished: $unpublished) {\n      items {\n        id\n        pageId\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n      nextCursor\n    }\n  }\n": typeof types.PageBlocksDocument,
    "\n  mutation PageCreate($input: SitePageInput!) {\n    pageCreate(input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n": typeof types.PageCreateDocument,
    "\n  mutation PageUpdate($id: String!, $input: SitePageInput!) {\n    pageUpdate(id: $id, input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n": typeof types.PageUpdateDocument,
    "\n  mutation PageDelete($id: String!) {\n    pageDelete(id: $id)\n  }\n": typeof types.PageDeleteDocument,
    "\n  mutation BlockCreate($input: SiteBlockInput!) {\n    blockCreate(input: $input) {\n      id\n      kind\n    }\n  }\n": typeof types.BlockCreateDocument,
    "\n  mutation BlockUpdate($id: String!, $input: SiteBlockInput!) {\n    blockUpdate(id: $id, input: $input) {\n      id\n      kind\n      sortOrder\n      published\n      propsJson\n    }\n  }\n": typeof types.BlockUpdateDocument,
    "\n  mutation BlockDelete($id: String!) {\n    blockDelete(id: $id)\n  }\n": typeof types.BlockDeleteDocument,
    "\n  query SessionScopes {\n    session {\n      scopes {\n        model\n        permission\n      }\n    }\n  }\n": typeof types.SessionScopesDocument,
    "\n  mutation SessionRefresh($refreshToken: String) {\n    sessionRefresh(refreshToken: $refreshToken) {\n      accessToken\n      refreshToken\n    }\n  }\n": typeof types.SessionRefreshDocument,
    "\n  query SessionPerson {\n    person {\n      email\n    }\n  }\n": typeof types.SessionPersonDocument,
};
const documents: Documents = {
    "\n  query DeviceMintLimitStatus {\n    deviceMintLimitStatus {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n": types.DeviceMintLimitStatusDocument,
    "\n  mutation DeviceMintLimitOverrideSet($limit: Int!) {\n    deviceMintLimitOverrideSet(limit: $limit) {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n": types.DeviceMintLimitOverrideSetDocument,
    "\n  mutation DeviceMintLimitOverrideClear {\n    deviceMintLimitOverrideClear {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n": types.DeviceMintLimitOverrideClearDocument,
    "\n  query AdminPersons($limit: Int, $cursor: String) {\n    persons(limit: $limit, cursor: $cursor) {\n      items {\n        email\n        firstName\n        lastName\n        validated\n        userId\n        scopes {\n          model\n          permission\n        }\n      }\n      nextCursor\n    }\n  }\n": types.AdminPersonsDocument,
    "\n  mutation AdminPersonInvite($input: PersonInviteInput!) {\n    personInvite(input: $input) {\n      accepted\n    }\n  }\n": types.AdminPersonInviteDocument,
    "\n  mutation AdminPersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n      email\n      validated\n      userId\n    }\n  }\n": types.AdminPersonUpdateDocument,
    "\n  mutation AdminEmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n": types.AdminEmailChangeDocument,
    "\n  mutation AdminPasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n": types.AdminPasswordForgetDocument,
    "\n  mutation AdminScopeCreate($input: ScopeInput!) {\n    scopeCreate(input: $input) {\n      userId\n      model\n      permission\n    }\n  }\n": types.AdminScopeCreateDocument,
    "\n  query Person {\n    person {\n      email\n      firstName\n      lastName\n    }\n  }\n": types.PersonDocument,
    "\n  query EmailVerification($token: String!) {\n    emailVerification(token: $token)\n  }\n": types.EmailVerificationDocument,
    "\n  query EmailChangeLink($token: String!) {\n    emailChangeLink(token: $token)\n  }\n": types.EmailChangeLinkDocument,
    "\n  mutation SessionLogin($input: SessionInput!) {\n    sessionLogin(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": types.SessionLoginDocument,
    "\n  mutation SessionDelete($refreshToken: String) {\n    sessionDelete(refreshToken: $refreshToken)\n  }\n": types.SessionDeleteDocument,
    "\n  mutation PersonRegister($input: PersonRegisterInput!) {\n    personRegister(input: $input) {\n      accepted\n    }\n  }\n": types.PersonRegisterDocument,
    "\n  mutation PersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n    }\n  }\n": types.PersonUpdateDocument,
    "\n  mutation EmailVerify($input: EmailVerifyInput!) {\n    emailVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": types.EmailVerifyDocument,
    "\n  mutation PersonRegisterRestart($input: RegisterRestartInput!) {\n    personRegisterRestart(input: $input) {\n      accepted\n    }\n  }\n": types.PersonRegisterRestartDocument,
    "\n  mutation EmailVerificationResend($input: EmailInput!) {\n    emailVerificationResend(input: $input) {\n      accepted\n    }\n  }\n": types.EmailVerificationResendDocument,
    "\n  mutation EmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n": types.EmailChangeDocument,
    "\n  mutation EmailChangeVerify($input: EmailChangeVerifyInput!) {\n    emailChangeVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": types.EmailChangeVerifyDocument,
    "\n  mutation PasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n": types.PasswordForgetDocument,
    "\n  mutation PasswordChange($input: PasswordChangeInput!) {\n    passwordChange(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": types.PasswordChangeDocument,
    "\n  mutation PasswordReset($input: PasswordResetInput!) {\n    passwordReset(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": types.PasswordResetDocument,
    "\n  mutation InviteAccept($input: InviteAcceptInput!) {\n    inviteAccept(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n": types.InviteAcceptDocument,
    "\n  query Jobs($cursor: String) {\n    jobs(cursor: $cursor) {\n      nextCursor\n      items {\n        id\n        kind\n        queue\n        status\n        outcome\n        createdAt\n        updatedAt\n        parentId\n        retryId\n        requestedBy\n        label\n        canRetry\n        attempts {\n          retry\n          startedAt\n          finishedAt\n          outcome\n        }\n      }\n    }\n  }\n": types.JobsDocument,
    "\n  mutation JobRetry($id: ID!) {\n    jobRetry(id: $id) {\n      id\n      status\n    }\n  }\n": types.JobRetryDocument,
    "\n  query SitePage($slug: String!) {\n    sitePage(slug: $slug) {\n      page {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      blocks {\n        id\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n    }\n  }\n": types.SitePageDocument,
    "\n  query SitePagesNav {\n    sitePagesNav {\n      slug\n      title\n      path\n      sortOrder\n    }\n  }\n": types.SitePagesNavDocument,
    "\n  query Pages($limit: Int, $cursor: String) {\n    pages(limit: $limit, cursor: $cursor) {\n      items {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      nextCursor\n    }\n  }\n": types.PagesDocument,
    "\n  query PageBlocks($pageId: String!, $cursor: String, $unpublished: Boolean) {\n    pageBlocks(pageId: $pageId, cursor: $cursor, unpublished: $unpublished) {\n      items {\n        id\n        pageId\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n      nextCursor\n    }\n  }\n": types.PageBlocksDocument,
    "\n  mutation PageCreate($input: SitePageInput!) {\n    pageCreate(input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n": types.PageCreateDocument,
    "\n  mutation PageUpdate($id: String!, $input: SitePageInput!) {\n    pageUpdate(id: $id, input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n": types.PageUpdateDocument,
    "\n  mutation PageDelete($id: String!) {\n    pageDelete(id: $id)\n  }\n": types.PageDeleteDocument,
    "\n  mutation BlockCreate($input: SiteBlockInput!) {\n    blockCreate(input: $input) {\n      id\n      kind\n    }\n  }\n": types.BlockCreateDocument,
    "\n  mutation BlockUpdate($id: String!, $input: SiteBlockInput!) {\n    blockUpdate(id: $id, input: $input) {\n      id\n      kind\n      sortOrder\n      published\n      propsJson\n    }\n  }\n": types.BlockUpdateDocument,
    "\n  mutation BlockDelete($id: String!) {\n    blockDelete(id: $id)\n  }\n": types.BlockDeleteDocument,
    "\n  query SessionScopes {\n    session {\n      scopes {\n        model\n        permission\n      }\n    }\n  }\n": types.SessionScopesDocument,
    "\n  mutation SessionRefresh($refreshToken: String) {\n    sessionRefresh(refreshToken: $refreshToken) {\n      accessToken\n      refreshToken\n    }\n  }\n": types.SessionRefreshDocument,
    "\n  query SessionPerson {\n    person {\n      email\n    }\n  }\n": types.SessionPersonDocument,
};

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 *
 *
 * @example
 * ```ts
 * const query = graphql(`query GetUser($id: ID!) { user(id: $id) { name } }`);
 * ```
 *
 * The query argument is unknown!
 * Please regenerate the types.
 */
export function graphql(source: string): unknown;

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query DeviceMintLimitStatus {\n    deviceMintLimitStatus {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n"): (typeof documents)["\n  query DeviceMintLimitStatus {\n    deviceMintLimitStatus {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeviceMintLimitOverrideSet($limit: Int!) {\n    deviceMintLimitOverrideSet(limit: $limit) {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n"): (typeof documents)["\n  mutation DeviceMintLimitOverrideSet($limit: Int!) {\n    deviceMintLimitOverrideSet(limit: $limit) {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeviceMintLimitOverrideClear {\n    deviceMintLimitOverrideClear {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n"): (typeof documents)["\n  mutation DeviceMintLimitOverrideClear {\n    deviceMintLimitOverrideClear {\n      defaultLimit\n      effectiveLimit\n      overrideActive\n      overrideTTLSeconds\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query AdminPersons($limit: Int, $cursor: String) {\n    persons(limit: $limit, cursor: $cursor) {\n      items {\n        email\n        firstName\n        lastName\n        validated\n        userId\n        scopes {\n          model\n          permission\n        }\n      }\n      nextCursor\n    }\n  }\n"): (typeof documents)["\n  query AdminPersons($limit: Int, $cursor: String) {\n    persons(limit: $limit, cursor: $cursor) {\n      items {\n        email\n        firstName\n        lastName\n        validated\n        userId\n        scopes {\n          model\n          permission\n        }\n      }\n      nextCursor\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminPersonInvite($input: PersonInviteInput!) {\n    personInvite(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation AdminPersonInvite($input: PersonInviteInput!) {\n    personInvite(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminPersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n      email\n      validated\n      userId\n    }\n  }\n"): (typeof documents)["\n  mutation AdminPersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n      email\n      validated\n      userId\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminEmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation AdminEmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminPasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation AdminPasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminScopeCreate($input: ScopeInput!) {\n    scopeCreate(input: $input) {\n      userId\n      model\n      permission\n    }\n  }\n"): (typeof documents)["\n  mutation AdminScopeCreate($input: ScopeInput!) {\n    scopeCreate(input: $input) {\n      userId\n      model\n      permission\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Person {\n    person {\n      email\n      firstName\n      lastName\n    }\n  }\n"): (typeof documents)["\n  query Person {\n    person {\n      email\n      firstName\n      lastName\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query EmailVerification($token: String!) {\n    emailVerification(token: $token)\n  }\n"): (typeof documents)["\n  query EmailVerification($token: String!) {\n    emailVerification(token: $token)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query EmailChangeLink($token: String!) {\n    emailChangeLink(token: $token)\n  }\n"): (typeof documents)["\n  query EmailChangeLink($token: String!) {\n    emailChangeLink(token: $token)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SessionLogin($input: SessionInput!) {\n    sessionLogin(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"): (typeof documents)["\n  mutation SessionLogin($input: SessionInput!) {\n    sessionLogin(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SessionDelete($refreshToken: String) {\n    sessionDelete(refreshToken: $refreshToken)\n  }\n"): (typeof documents)["\n  mutation SessionDelete($refreshToken: String) {\n    sessionDelete(refreshToken: $refreshToken)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PersonRegister($input: PersonRegisterInput!) {\n    personRegister(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation PersonRegister($input: PersonRegisterInput!) {\n    personRegister(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n    }\n  }\n"): (typeof documents)["\n  mutation PersonUpdate($input: PersonUpdateInput!) {\n    personUpdate(input: $input) {\n      firstName\n      lastName\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation EmailVerify($input: EmailVerifyInput!) {\n    emailVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"): (typeof documents)["\n  mutation EmailVerify($input: EmailVerifyInput!) {\n    emailVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PersonRegisterRestart($input: RegisterRestartInput!) {\n    personRegisterRestart(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation PersonRegisterRestart($input: RegisterRestartInput!) {\n    personRegisterRestart(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation EmailVerificationResend($input: EmailInput!) {\n    emailVerificationResend(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation EmailVerificationResend($input: EmailInput!) {\n    emailVerificationResend(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation EmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation EmailChange($input: EmailChangeInput!) {\n    emailChange(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation EmailChangeVerify($input: EmailChangeVerifyInput!) {\n    emailChangeVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"): (typeof documents)["\n  mutation EmailChangeVerify($input: EmailChangeVerifyInput!) {\n    emailChangeVerify(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n"): (typeof documents)["\n  mutation PasswordForget($input: PasswordForgetInput!) {\n    passwordForget(input: $input) {\n      accepted\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PasswordChange($input: PasswordChangeInput!) {\n    passwordChange(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"): (typeof documents)["\n  mutation PasswordChange($input: PasswordChangeInput!) {\n    passwordChange(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PasswordReset($input: PasswordResetInput!) {\n    passwordReset(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"): (typeof documents)["\n  mutation PasswordReset($input: PasswordResetInput!) {\n    passwordReset(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation InviteAccept($input: InviteAcceptInput!) {\n    inviteAccept(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"): (typeof documents)["\n  mutation InviteAccept($input: InviteAcceptInput!) {\n    inviteAccept(input: $input) {\n      accessToken\n      refreshToken\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Jobs($cursor: String) {\n    jobs(cursor: $cursor) {\n      nextCursor\n      items {\n        id\n        kind\n        queue\n        status\n        outcome\n        createdAt\n        updatedAt\n        parentId\n        retryId\n        requestedBy\n        label\n        canRetry\n        attempts {\n          retry\n          startedAt\n          finishedAt\n          outcome\n        }\n      }\n    }\n  }\n"): (typeof documents)["\n  query Jobs($cursor: String) {\n    jobs(cursor: $cursor) {\n      nextCursor\n      items {\n        id\n        kind\n        queue\n        status\n        outcome\n        createdAt\n        updatedAt\n        parentId\n        retryId\n        requestedBy\n        label\n        canRetry\n        attempts {\n          retry\n          startedAt\n          finishedAt\n          outcome\n        }\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation JobRetry($id: ID!) {\n    jobRetry(id: $id) {\n      id\n      status\n    }\n  }\n"): (typeof documents)["\n  mutation JobRetry($id: ID!) {\n    jobRetry(id: $id) {\n      id\n      status\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SitePage($slug: String!) {\n    sitePage(slug: $slug) {\n      page {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      blocks {\n        id\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n    }\n  }\n"): (typeof documents)["\n  query SitePage($slug: String!) {\n    sitePage(slug: $slug) {\n      page {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      blocks {\n        id\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SitePagesNav {\n    sitePagesNav {\n      slug\n      title\n      path\n      sortOrder\n    }\n  }\n"): (typeof documents)["\n  query SitePagesNav {\n    sitePagesNav {\n      slug\n      title\n      path\n      sortOrder\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Pages($limit: Int, $cursor: String) {\n    pages(limit: $limit, cursor: $cursor) {\n      items {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      nextCursor\n    }\n  }\n"): (typeof documents)["\n  query Pages($limit: Int, $cursor: String) {\n    pages(limit: $limit, cursor: $cursor) {\n      items {\n        id\n        slug\n        title\n        lead\n        sortOrder\n        published\n        nav\n      }\n      nextCursor\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query PageBlocks($pageId: String!, $cursor: String, $unpublished: Boolean) {\n    pageBlocks(pageId: $pageId, cursor: $cursor, unpublished: $unpublished) {\n      items {\n        id\n        pageId\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n      nextCursor\n    }\n  }\n"): (typeof documents)["\n  query PageBlocks($pageId: String!, $cursor: String, $unpublished: Boolean) {\n    pageBlocks(pageId: $pageId, cursor: $cursor, unpublished: $unpublished) {\n      items {\n        id\n        pageId\n        kind\n        sortOrder\n        published\n        propsJson\n      }\n      nextCursor\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PageCreate($input: SitePageInput!) {\n    pageCreate(input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n"): (typeof documents)["\n  mutation PageCreate($input: SitePageInput!) {\n    pageCreate(input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PageUpdate($id: String!, $input: SitePageInput!) {\n    pageUpdate(id: $id, input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n"): (typeof documents)["\n  mutation PageUpdate($id: String!, $input: SitePageInput!) {\n    pageUpdate(id: $id, input: $input) {\n      id\n      slug\n      title\n      lead\n      sortOrder\n      published\n      nav\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PageDelete($id: String!) {\n    pageDelete(id: $id)\n  }\n"): (typeof documents)["\n  mutation PageDelete($id: String!) {\n    pageDelete(id: $id)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation BlockCreate($input: SiteBlockInput!) {\n    blockCreate(input: $input) {\n      id\n      kind\n    }\n  }\n"): (typeof documents)["\n  mutation BlockCreate($input: SiteBlockInput!) {\n    blockCreate(input: $input) {\n      id\n      kind\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation BlockUpdate($id: String!, $input: SiteBlockInput!) {\n    blockUpdate(id: $id, input: $input) {\n      id\n      kind\n      sortOrder\n      published\n      propsJson\n    }\n  }\n"): (typeof documents)["\n  mutation BlockUpdate($id: String!, $input: SiteBlockInput!) {\n    blockUpdate(id: $id, input: $input) {\n      id\n      kind\n      sortOrder\n      published\n      propsJson\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation BlockDelete($id: String!) {\n    blockDelete(id: $id)\n  }\n"): (typeof documents)["\n  mutation BlockDelete($id: String!) {\n    blockDelete(id: $id)\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SessionScopes {\n    session {\n      scopes {\n        model\n        permission\n      }\n    }\n  }\n"): (typeof documents)["\n  query SessionScopes {\n    session {\n      scopes {\n        model\n        permission\n      }\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SessionRefresh($refreshToken: String) {\n    sessionRefresh(refreshToken: $refreshToken) {\n      accessToken\n      refreshToken\n    }\n  }\n"): (typeof documents)["\n  mutation SessionRefresh($refreshToken: String) {\n    sessionRefresh(refreshToken: $refreshToken) {\n      accessToken\n      refreshToken\n    }\n  }\n"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SessionPerson {\n    person {\n      email\n    }\n  }\n"): (typeof documents)["\n  query SessionPerson {\n    person {\n      email\n    }\n  }\n"];

export function graphql(source: string) {
  return (documents as any)[source] ?? {};
}

export type DocumentType<TDocumentNode extends DocumentNode<any, any>> = TDocumentNode extends DocumentNode<  infer TType,  any>  ? TType  : never;