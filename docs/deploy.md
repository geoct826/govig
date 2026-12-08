# Deploy

Deploy Go and the Vite admin with `govig deploy stage` or `govig deploy prod`. Bare `govig deploy` prints usage and exits. Bootstrap the first admin separately.

## Commands

```bash
govig deploy stage
govig deploy prod
```

Each command loads `config/<env>.env`, builds the Vite app using its public build settings, with shell overrides for keys present in the config file, requires JWT keys under `env/<env>/`, writes an injected `app.yaml` and an ignore file that uploads only `env/<env>/`, and deploys `index.yaml` to `GCP_PROJECT`. It checks the required Datastore indexes until they are ready, up to 15 minutes. The command deploys and promotes the app with `queue.yaml` and `cron.yaml` after that check passes.

`govig build` still builds with `config/prod.env` only.

App Engine serves the Vite bundle from `dist/app/`. Publish the Expo web bundle separately through Firebase Hosting.

## GCP_PROJECT

`GCP_PROJECT` is required in `config/stage.env` and `config/prod.env`. An empty value fails and names the file. The project id is not hardcoded in the `govig` binary. Operators fill the value before the first deploy to that env.

## Secrets

Deploy requires `env/<env>/private.key` and `env/<env>/public.key`. The ignore file uploads that env directory and skips `env/dev/` and the other deploy env. Config file layout and key meanings are `docs/config.md`.

## Prerequisites

- `gcloud` on `PATH`, authenticated for the target project
- An App Engine app already created on that project
- Permission to deploy and list composite Datastore indexes
- Operator-filled `PUBLIC_BASE_URL`, `CORS_ORIGINS`, and `GCP_PROJECT` in `config/<env>.env`
- Matching secrets under `env/<env>/`

## Expo web release

The Expo product web app has its own Firebase Hosting release. The checked-in `firebase.json` serves each static route at its clean URL. Unknown URLs return HTTP 404 and `/home` redirects to `/`. Staging sends `X-Robots-Tag: noindex`. [Firebase Hosting configuration](https://firebase.google.com/docs/hosting/full-config)

1. In `config/stage.env`, set `EXPO_PUBLIC_API_URL` to the stage API's full HTTPS endpoint, for example `https://api-stage.example.com/graphql`. Set `EXPO_PUBLIC_SITE_URL` to the product site’s HTTPS origin. Add the exact product web origin, such as `https://YOUR_STAGE_SITE_ID.web.app`, to the comma-separated `CORS_ORIGINS` alongside any existing origins. Deploy the backend with `govig deploy stage` after changing CORS.
2. Create or select a Firebase Hosting site for stage. With the Firebase CLI installed and signed in, bind the target once from the Govig root. Use the Firebase project ID and the Hosting site ID for your stage environment. [Firebase deploy targets](https://firebase.google.com/docs/hosting/multisites#step_3_set_up_deploy_targets_for_your_sites)

   ```bash
   firebase target:apply hosting stage YOUR_STAGE_SITE_ID --project YOUR_STAGE_FIREBASE_PROJECT
   ```

3. Build and deploy from the Govig root. The build reads the named config file and writes `dist/product/stage/`. Set `EXPO_ACCOUNT` to `on` or `off` in that file before the build. The API URL and that account setting go into the public bundle. Keep credentials out of it. [Expo environment variables](https://docs.expo.dev/guides/environment-variables/)

   ```bash
   govig build product stage &&
     firebase deploy --only hosting:stage --project YOUR_STAGE_FIREBASE_PROJECT
   ```

4. Open a published page directly on the Hosting origin and reload it. When `EXPO_ACCOUNT` is `on`, open `/account/sign-in` and complete a sign-in with a stage test account. When it is `off`, open `/account/sign-in` and confirm that the site returns to Home. In the browser network panel, check that the CMS requests use the configured stage GraphQL URL and return successfully. Seed stage CMS content before building a new site. The export requires a published home page and the current CMS API. See [Pages CMS](pages.md#seed).

For production, use `prod`, `config/prod.env`, and the production Firebase project and site. The production artifact is `dist/product/prod/`. Build it with the production API URL and product origin before deploying `hosting:prod`. Submit the production `/sitemap.xml` URL in Search Console. Inspect a public page’s source to confirm its canonical URL. Rebuild and deploy after CMS edits, including unpublishing.

If a web release fails, select the previous working release in the site's Firebase Hosting release history and choose **Roll back**. Repeat the direct-route and API checks after rollback. This restores the prior web bundle and Hosting configuration. Backend releases and CMS data have their own lifecycle. [Firebase rollback](https://firebase.google.com/docs/hosting/manage-hosting-resources#roll-back)
