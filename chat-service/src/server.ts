import express, { Request, Response } from "express";

export const app = express();
app.use(express.json());

app.get("/ping", (_req: Request, res: Response) => {
  res.json({ status: "ok" });
});

if (require.main === module) {
  const port = process.env.PORT ?? 3000;
  app.listen(port, () => console.log(`chat-service listening on :${port}`));
}
