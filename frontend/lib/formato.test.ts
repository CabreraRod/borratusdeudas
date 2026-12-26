import { describe, expect, it } from "vitest";
import { digitoVerificador, formatearCuit, validarCuit } from "./cuit";
import { nombreLegible } from "./nombres";
import { aCampo, fechaLarga, leerPesos, leerTasa, mesDelPlan, periodoLargo, pesos, pesosExacto, porcentaje } from "./pesos";

describe("validarCuit", () => {
  it.each([
    ["20123456786", true],
    ["20-12345678-6", true],
    ["20 12345678 6", true],
    ["30-54668997-9", true], // YPF
    ["23-12345693-9", true], // prefijo 23 porque con 20 daría 10
    ["20123456785", false],
    ["2012345678", false],
    ["201234567861", false],
    ["2012345678A", false],
  ])("%s → %s", (entrada, ok) => {
    expect(validarCuit(entrada).ok).toBe(ok);
  });

  it("explica el motivo", () => {
    expect(validarCuit("20-1234")).toEqual({ ok: false, motivo: "incompleto" });
    expect(validarCuit("20123456785")).toEqual({ ok: false, motivo: "verificador" });
  });

  it("dígito 10 no tiene CUIT válido", () => {
    expect(digitoVerificador("2012345693")).toBeNull();
  });
});

describe("formatearCuit", () => {
  it.each([
    ["", ""],
    ["20", "20"],
    ["201", "20-1"],
    ["2012345678", "20-12345678"],
    ["20123456786", "20-12345678-6"],
    ["20-12345678-69999", "20-12345678-6"],
  ])("%s → %s", (entrada, salida) => {
    expect(formatearCuit(entrada)).toBe(salida);
  });
});

describe("pesos", () => {
  // Intl usa espacio duro entre $ y el número.
  const n = (s: string) => s.replace(/ /g, " ");
  it("formatea en es-AR", () => {
    expect(n(pesos(148_300_000))).toBe("$ 1.483.000");
    expect(n(pesos(150))).toBe("$ 1,50");
    expect(n(pesosExacto(148_300_000))).toBe("$ 1.483.000,00");
  });
});

describe("leerPesos", () => {
  it.each([
    ["150.000", "150000"],
    ["150000", "150000"],
    ["$ 150.000,50", "150000.50"],
    ["1.500.000", "1500000"],
    ["1500,5", "1500.5"],
    ["1500.5", "1500.5"],
    ["007", "7"],
    ["0", "0"],
    ["", null],
    ["15.00.000", null],
    ["150,000", null],
    ["abc", null],
    ["-5", null],
    ["1234567890123456", null],
  ])("%s → %s", (entrada, salida) => {
    expect(leerPesos(entrada)).toBe(salida);
  });
});

describe("leerTasa", () => {
  it.each([
    ["96", "96"],
    ["96,5", "96.5"],
    ["96.5 %", "96.5"],
    ["", null],
    ["mucha", null],
  ])("%s → %s", (entrada, salida) => {
    expect(leerTasa(entrada)).toBe(salida);
  });
});

describe("fechas", () => {
  it("periodo", () => expect(periodoLargo("2026-10")).toBe("octubre de 2026"));
  it("mes del plan cruza de año", () => {
    expect(mesDelPlan(3, new Date(2026, 10, 15))).toBe("febrero de 2027");
  });
});

describe("nombreLegible", () => {
  it.each([
    ["BANCO DE LA PROVINCIA DE BUENOS AIRES", "Banco de la Provincia de Buenos Aires"],
    ["BANCO BBVA ARGENTINA S.A.", "Banco BBVA Argentina S.A."],
    ["INDUSTRIAL AND COMMERCIAL BANK OF CHINA (ARGENTINA) S.A.U.", "Industrial And Commercial Bank Of China (Argentina) S.A.U."],
    ["BANCO DE LA PAMPA SA", "Banco de la Pampa SA"],
    ["BRUBANK S.A.U.", "Brubank S.A.U."],
    ["HSBC BANK ARGENTINA S.A.", "HSBC Bank Argentina S.A."],
    ["CAJA DE CREDITO", "Caja de Credito"],
  ])("%s", (entrada, salida) => expect(nombreLegible(entrada)).toBe(salida));
});

it("aCampo se puede volver a leer", () => {
  expect(aCampo(148300000)).toBe("1.483.000");
  expect(leerPesos(aCampo(148300050))).toBe("1483000.50");
});

it("porcentaje y fechaLarga en formato argentino", () => {
  expect(porcentaje(79.59)).toBe("79,6 %");
  expect(fechaLarga(new Date(2026, 11, 18))).toBe("viernes 18 de diciembre");
});
