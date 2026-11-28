import { Link, useLocation } from "react-router"
import { MoreHorizontalIcon } from "lucide-react"
import * as React from "react"

import {
  EnabledBadge,
  RunStatusBadge,
  SwitchState,
} from "@/components/automation/status"
import { DataTable, type DataTableColumn } from "@/components/data-table"
import { faDateTime, faDigits } from "@/components/persian-digits"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@workspace/ui/components/dropdown-menu"
import { Switch } from "@workspace/ui/components/switch"

import {
  automationFormLinkState,
  automationRoute,
  destinationTypeLabels,
  type WorkflowItem,
} from "@/lib/automation"

// The workflow collection's table, shared by the automation overview and the
// run screens. One workflow per source channel, so a row is a channel and what
// it publishes.

// Physical left, not RTL start: the actions column stays pinned while the
// table scrolls under it, and bg-background keeps text from showing through.
const ACTIONS_HEAD = "w-12 text-end"
const ACTIONS_CELL = "sticky left-0 z-10 bg-background text-end"

export function WorkflowsTable({
  workflows,
  channelTitles,
  canManage,
  onDelete,
  onToggle,
  toggleError,
}: {
  workflows: WorkflowItem[]
  channelTitles: Map<number, string>
  canManage: boolean
  onDelete: (workflow: WorkflowItem) => void
  onToggle: (workflow: WorkflowItem, enabled: boolean) => void
  // The backend's refusal of the last toggle, by workflow id. The row shows it
  // and keeps the state the server holds: a switch is never left looking active
  // for a workflow the server said it would not run.
  toggleError?: { id: number; message: string } | null
}) {
  // The editor is a page of its own, and a save or a cancel there comes back to
  // the view this row was read from — the tab, the query, the page.
  const location = useLocation()
  const back = automationFormLinkState(location.pathname + location.search)
  const titleOf = (workflow: WorkflowItem) =>
    workflow.channel?.title ??
    channelTitles.get(workflow.managedChannelID) ??
    `کانال ${workflow.managedChannelID}`
  const columns: DataTableColumn<WorkflowItem>[] = [
    {
      id: "workflow-name",
      header: "نام ورک‌فلو",
      cell: (workflow) => (
        <span className="flex flex-col gap-0.5">
          <Link
            to={automationRoute.runs(workflow.id)}
            className="underline-offset-4 hover:underline"
          >
            {workflow.name || `ورک‌فلو ${workflow.id}`}
          </Link>
          {workflow.description && (
            <span className="text-xs font-normal text-muted-foreground">
              {workflow.description}
            </span>
          )}
          <span className="text-xs font-normal text-muted-foreground">
            کانال مبدأ: {titleOf(workflow)}
          </span>
        </span>
      ),
      className: "font-medium",
    },
    {
      id: "status",
      header: "وضعیت",
      cell: (workflow) => (
        <span className="flex flex-col gap-1">
          <span className="flex items-center gap-2">
            <EnabledBadge enabled={workflow.enabled} />
          </span>
          {toggleError?.id === workflow.id && (
            <span
              role="alert"
              className="max-w-56 text-xs font-medium text-destructive"
            >
              {toggleError.message}
            </span>
          )}
        </span>
      ),
    },
    {
      id: "ai",
      header: "هوش مصنوعی",
      cell: (workflow) => (
        <EnabledBadge enabled={workflow.aiEnabled} />
      ),
    },
    {
      id: "destinations",
      header: "مقاصد",
      cell: (workflow) =>
        workflow.destinations.length === 0 ? (
          <span className="text-xs text-muted-foreground">—</span>
        ) : (
          <span className="flex flex-wrap gap-1">
            {(
              Object.entries(destinationTypeLabels) as [
                keyof typeof destinationTypeLabels,
                string,
              ][]
            )
              .map(([type, label]) => {
                const count = workflow.destinations.filter(
                  (destination) => destination.type === type
                ).length
                return count > 0 ? (
                  <Badge key={type} variant="outline">
                    {label} {faDigits(count)}
                  </Badge>
                ) : null
              })
              .filter(Boolean)}
          </span>
        ),
    },
    {
      id: "last-run",
      header: "آخرین اجرا",
      cell: (workflow) =>
        workflow.lastRun ? faDateTime(workflow.lastRun.createdAt) : "—",
      className: "text-muted-foreground",
    },
    {
      id: "result",
      header: "نتیجه",
      cell: (workflow) =>
        workflow.lastRun ? (
          <RunStatusBadge status={workflow.lastRun.status} />
        ) : (
          <span className="text-xs text-muted-foreground">—</span>
        ),
    },
  ]
  return (
    <DataTable<WorkflowItem>
      rows={workflows}
      columns={columns}
      getRowKey={(workflow) => workflow.id}
      actionsHeader={<span className="sr-only">عملیات</span>}
      actionsHeaderClassName={ACTIONS_HEAD}
      actionsCellClassName={ACTIONS_CELL}
      actions={(workflow) =>
        canManage ? (
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`عملیات ورک‌فلوی ${titleOf(workflow)}`}
                />
              }
            >
              <MoreHorizontalIcon />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem
                render={
                  <Link
                    to={automationRoute.editWorkflow(workflow.id)}
                    state={back}
                  />
                }
              >
                ویرایش
              </DropdownMenuItem>
              <DropdownMenuItem
                render={<Link to={automationRoute.runs(workflow.id)} />}
              >
                تاریخچه اجراها
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                variant="destructive"
                onClick={() => onDelete(workflow)}
              >
                حذف
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        ) : null
      }
    />
  )
}
