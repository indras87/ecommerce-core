export const clerkMiddleware = () => (context, next) => {
  context.locals.auth = () => ({ isAuthenticated: true, userId: "user_demo", getToken: async () => "demo" });
  return next();
};
