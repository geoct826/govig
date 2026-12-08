# Object storage

Object storage currently ships as `service.PutObject` and `service.DeleteObject`. For a future image upload endpoint, mount a handler in the owning domain, authorize the caller, and map `ErrObjectStorageOff` to HTTP 503.

## Config

`OBJECT_BUCKET` in `config/<env>.env`. Empty means storage is off (`ErrObjectStorageOff`). Set the GCS bucket name per environment when a domain needs uploads.

## Put

`PutObject(ctx, name, data)`:

- Requires a non-empty `OBJECT_BUCKET` and object `name` (caller-supplied; ignore any client filename)
- Sniffs JPEG, PNG, WebP, and GIF (`http.DetectContentType`)
- Uploads with the App Engine access token for `devstorage.read_write`
- Sets `cacheControl` to a long public max-age. The bucket’s access policy determines whether the returned URL is readable.
- Returns `https://storage.googleapis.com/<bucket>/<name>`

## Delete

`DeleteObject(ctx, src)` removes the object when `src` is a public URL in the configured bucket. HTTP 404 from GCS is success. URLs outside the bucket are rejected.
