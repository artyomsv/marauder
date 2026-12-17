import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";

import { type DeliveryStatus } from "@/lib/api";
import { ImportResults } from "./ImportResults";

function delivery(
  label: string,
  day: number,
  state: DeliveryStatus["import_state"],
  detail = "",
): DeliveryStatus {
  return {
    label,
    infohash: `TEST-${label}-${day}`,
    delivered_at: `1970-01-0${day}T00:00:00Z`,
    state: "seeding",
    percent_done: 1,
    import_state: state,
    import_detail: detail,
  };
}

describe("ImportResults", () => {
  it("shows the newest version of a torrent only", () => {
    render(
      <ImportResults
        episodes={[]}
        releases={[
          delivery("TEST", 2, "imported", "S01E02 to TEST Show"),
          delivery("TEST", 1, "blocked", "TEST old reason"),
        ]}
      />,
    );
    expect(screen.getByText(/S01E02 to TEST Show/)).toBeInTheDocument();
    expect(screen.queryByText(/TEST old reason/)).not.toBeInTheDocument();
  });

  it("shows only problems for a torrent per episode", () => {
    render(
      <ImportResults
        episodes={[
          delivery("s01e01", 1, "imported", "S01E01 to TEST Show"),
          delivery("s01e02", 2, "blocked", "TEST reason"),
        ]}
        releases={[]}
      />,
    );
    expect(screen.getByText(/s01e02.*TEST reason/)).toBeInTheDocument();
    expect(screen.queryByText(/S01E01 to TEST Show/)).not.toBeInTheDocument();
  });

  it("is empty when nobody asks Sonarr", () => {
    const { container } = render(
      <ImportResults episodes={[]} releases={[delivery("TEST", 1, "")]} />,
    );
    expect(container).toBeEmptyDOMElement();
  });
});
