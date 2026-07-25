import { render, screen } from "@testing-library/react";
import { describe, it, expect } from "vitest";
import { StatusChip } from "./StatusChip";

describe("StatusChip", () => {
  it("renders the status label and success styling for Approved", () => {
    render(<StatusChip status="Approved" />);
    const chip = screen.getByText("Approved");
    expect(chip).toBeInTheDocument();
    expect(chip.className).toContain("text-success");
  });
});
