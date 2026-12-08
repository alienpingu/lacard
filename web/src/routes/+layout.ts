// The app is a client-rendered SPA. This keeps web components and cookie-based
// auth working the same in dev and production (nginx serves index.html).
export const ssr = false;
export const prerender = false;
