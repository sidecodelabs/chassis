// Package ctxx carries request-scoped metadata on a [context.Context].
//
// [Meta] is the request's metadata: correlation IDs, details of the client
// app and device, and the shape of the request itself. Attach it with
// [WithMeta] (the HTTP middleware does this for incoming requests) and read
// it back with [MetaFrom].
//
// The caller's auth token is deliberately kept out of [Meta], which is meant
// to be logged. It travels separately as a [Token] (see [WithAuthToken] and
// [AuthTokenFrom]), a type that redacts itself wherever it is printed,
// logged, or marshalled.
//
// ctxx is a plain container: it neither validates nor defaults anything.
// Values arriving from clients are untrusted and must be checked where they
// enter the process, before they are stored here.
package ctxx
