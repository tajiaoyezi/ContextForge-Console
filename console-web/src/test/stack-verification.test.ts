import { describe, it, expect } from "vitest";
import { readFileSync } from "fs";
import { resolve } from "path";
import pkg from "../../package.json";

// SCEN-1.5.3 / AC3
describe("TEST-1.5.3: frontend stack is Next.js + React + TS + Tailwind", () => {
  it("has required dependencies", () => {
    expect(pkg.dependencies.next).toBeDefined();
    expect(pkg.dependencies.react).toBeDefined();
    expect(pkg.dependencies["@tanstack/react-query"]).toBeDefined();
    expect(pkg.devDependencies.tailwindcss).toBeDefined();
    expect(pkg.devDependencies.typescript).toBeDefined();
  });

  it("has Next.js config file", () => {
    const nextConfig = readFileSync(
      resolve(__dirname, "../../next.config.ts"),
      "utf-8"
    );
    expect(nextConfig).toContain("next");
  });

  it("has Tailwind CSS globals import", () => {
    const css = readFileSync(
      resolve(__dirname, "../../src/app/globals.css"),
      "utf-8"
    );
    expect(css).toContain("tailwindcss");
  });
});

// SCEN-1.5.4 / AC4
describe("TEST-1.5.4: frontend does not connect to Core directly", () => {
  it("api client base URL points to BFF not Core", () => {
    const source = readFileSync(
      resolve(__dirname, "../../src/lib/api-client.ts"),
      "utf-8"
    );
    expect(source).toContain("localhost:8080");
    // Core gRPC/HTTP 常见端口不应出现
    expect(source).not.toMatch(/localhost:50051/);
    expect(source).not.toMatch(/localhost:50052/);
  });
});
