import * as React from "react"

import { SearchInput } from "@/components/search-input"

type DataToolbarSearch = {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  name?: string
  className?: string
}

export type DataToolbarProps = {
  search?: DataToolbarSearch
  searchPosition?: "before-filters" | "after-filters"
  filters?: React.ReactNode
  actions?: React.ReactNode
  className?: string
}

export function DataToolbar({
  search,
  searchPosition = "before-filters",
  filters,
  actions,
  className,
}: DataToolbarProps) {
  return (
    <div
      data-slot="data-toolbar"
      className={`flex min-w-0 flex-wrap items-center gap-3 ${className ?? ""}`}
    >
      {searchPosition === "after-filters" ? (
        <>
          {filters ? (
            <div
              data-slot="data-toolbar-filters"
              className={`flex min-w-0 flex-wrap items-center gap-2 ${
                search ? "w-fit shrink-0" : "w-full"
              }`}
            >
              {filters}
            </div>
          ) : null}
          {search ? (
            <SearchInput
              {...search}
              className={search.className ?? "min-w-0 flex-1"}
            />
          ) : null}
        </>
      ) : (
        <>
          {search ? (
            <SearchInput
              {...search}
              className={search.className ?? "min-w-0 flex-1"}
            />
          ) : null}
          {filters ? (
            <div
              data-slot="data-toolbar-filters"
              className="flex w-full min-w-0 flex-wrap items-center gap-2"
            >
              {filters}
            </div>
          ) : null}
        </>
      )}
      {actions ? (
        <div
          data-slot="data-toolbar-actions"
          className="ms-auto flex flex-wrap items-center gap-2"
        >
          {actions}
        </div>
      ) : null}
    </div>
  )
}
