import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { texts } from "@/core/texts";
import { DatePicker } from "@/core/ui/date-picker";

function Controlled({ initial, onChange }: { initial?: Date; onChange: (d?: Date) => void }) {
  const [value, setValue] = useState<Date | undefined>(initial);
  return (
    <DatePicker
      value={value}
      onChange={(d) => {
        setValue(d);
        onChange(d);
      }}
    />
  );
}

describe("DatePicker", () => {
  it("muestra el texto por defecto sin fecha", () => {
    render(<DatePicker value={undefined} onChange={() => {}} />);
    expect(screen.getByRole("button", { name: texts.ui.pickDate })).toBeInTheDocument();
  });

  it("abre el calendario en español, elige un día y muestra la fecha formateada", async () => {
    const onChange = vi.fn<(d?: Date) => void>();
    render(<Controlled initial={new Date(2026, 2, 10)} onChange={onChange} />);

    await userEvent.click(screen.getByRole("button", { name: "10 de marzo de 2026" }));
    expect(await screen.findByText("marzo 2026")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /15 de marzo de 2026/ }));
    expect(onChange).toHaveBeenCalledWith(new Date(2026, 2, 15));
    expect(screen.getByRole("button", { name: "15 de marzo de 2026" })).toBeInTheDocument();
  });
});
