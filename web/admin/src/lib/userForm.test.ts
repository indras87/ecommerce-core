import { describe, expect, it } from "vitest";
import { validateUser, type UserInput } from "./userForm";

const ok: UserInput = { firstName: "Budi", lastName: "Santoso", username: "budi_s", email: "budi@example.com", password: "rahasia123" };

describe("validateUser", () => {
  it("input valid tanpa error", () => {
    expect(validateUser(ok)).toEqual({});
  });

  it("nama dan username 2-50 karakter", () => {
    for (const k of ["firstName", "lastName", "username"] as const) {
      expect(validateUser({ ...ok, [k]: "a" })[k]).toBeTruthy();
      expect(validateUser({ ...ok, [k]: " a " })[k]).toBeTruthy();
      expect(validateUser({ ...ok, [k]: "a".repeat(51) })[k]).toBeTruthy();
      expect(validateUser({ ...ok, [k]: "a".repeat(50) })).toEqual({});
    }
    expect(validateUser({ ...ok, firstName: "Bu\u0000di" }).firstName).toBeTruthy();
  });

  it("password 8-50 karakter", () => {
    expect(validateUser({ ...ok, password: "1234567" }).password).toBeTruthy();
    expect(validateUser({ ...ok, password: "x".repeat(51) }).password).toBeTruthy();
    expect(validateUser({ ...ok, password: "12345678" })).toEqual({});
  });

  it("format email", () => {
    for (const email of ["", "budi", "budi@", "budi@example", "bu di@example.com", "@example.com"]) expect(validateUser({ ...ok, email }).email).toBeTruthy();
  });
});
