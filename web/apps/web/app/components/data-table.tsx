import * as React from "react"

import {
  Table,
  TableActionsCell,
  TableActionsHead,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { Skeleton } from "@workspace/ui/components/skeleton"

import { EmptyState } from "@/components/states"

export type DataTableColumn<Row> = {
  id: string
  header: React.ReactNode
  // Keep row content concise and truncate long values in the column composition;
  // the shared table density is intentionally fixed rather than content-driven.
  cell: (row: Row) => React.ReactNode
  className?: string
  headerClassName?: string
  dir?: "ltr" | "rtl" | "auto"
}

export type DataTableProps<Row> = {
  rows: readonly Row[]
  columns: readonly DataTableColumn<Row>[]
  getRowKey: (row: Row) => React.Key
  getRowProps?: (row: Row) => React.ComponentProps<"tr"> & {
    [attribute: `data-${string}`]: string | number | undefined
  }
  actions?: (row: Row) => React.ReactNode
  actionsHeader?: React.ReactNode
  actionsHeaderClassName?: string
  actionsCellClassName?: string
  loading?: boolean
  emptyState?: React.ReactNode
  errorState?: React.ReactNode
  scrollLabel?: string
  className?: string
}

export function DataTable<Row>({
  rows,
  columns,
  getRowKey,
  getRowProps,
  actions,
  actionsHeader = "عملیات",
  actionsHeaderClassName,
  actionsCellClassName,
  loading = false,
  emptyState = <EmptyState title="موردی برای نمایش نیست" variant="compact" />,
  errorState,
  scrollLabel = "جدول قابل پیمایش افقی",
  className,
}: DataTableProps<Row>) {
  const columnCount = columns.length + (actions ? 1 : 0)

  return (
    <Table
      data-component="data-table"
      scrollLabel={scrollLabel}
      className={className}
      aria-busy={loading || undefined}
    >
      <TableHeader>
        <TableRow>
          {columns.map((column) => (
            <TableHead key={column.id} className={column.headerClassName}>
              {column.header}
            </TableHead>
          ))}
          {actions ? (
            <TableActionsHead className={actionsHeaderClassName}>
              {actionsHeader}
            </TableActionsHead>
          ) : null}
        </TableRow>
      </TableHeader>
      <TableBody>
        {loading && rows.length === 0 && errorState == null ? (
          Array.from({ length: 3 }, (_, rowIndex) => (
            <TableRow key={`loading-${rowIndex}`} aria-hidden="true">
              {columns.map((column) => (
                <TableCell key={column.id}>
                  <Skeleton className="h-4 w-full" />
                </TableCell>
              ))}
              {actions ? (
                <TableActionsCell>
                  <Skeleton className="h-4 w-full" />
                </TableActionsCell>
              ) : null}
            </TableRow>
          ))
        ) : rows.length === 0 && errorState != null ? (
          <TableRow>
            <TableCell
              colSpan={Math.max(columnCount, 1)}
              role="alert"
              className="py-8 text-center text-muted-foreground"
            >
              {errorState}
            </TableCell>
          </TableRow>
        ) : rows.length === 0 ? (
          <TableRow>
            <TableCell
              colSpan={Math.max(columnCount, 1)}
              className="py-8 text-center text-muted-foreground"
            >
              {emptyState}
            </TableCell>
          </TableRow>
        ) : (
          <>
            {errorState != null ? (
              <TableRow>
                <TableCell
                  colSpan={Math.max(columnCount, 1)}
                  role="alert"
                  className="py-3 text-destructive"
                >
                  {errorState}
                </TableCell>
              </TableRow>
            ) : null}
            {rows.map((row) => (
              <TableRow {...getRowProps?.(row)} key={getRowKey(row)}>
                {columns.map((column) => (
                  <TableCell
                    key={column.id}
                    className={column.className}
                    dir={column.dir}
                  >
                    {column.cell(row)}
                  </TableCell>
                ))}
                {actions ? (
                  <TableActionsCell className={actionsCellClassName}>
                    {actions(row)}
                  </TableActionsCell>
                ) : null}
              </TableRow>
            ))}
          </>
        )}
      </TableBody>
    </Table>
  )
}
