// Generic client-side table built on TanStack Table v9: sortable headers
// (shift-click multi-sorts), drag-and-drop column reordering, resizable
// columns that always fit the container width, and row anchors.
// The toolbar (search, filters, column menu) lives in TableToolbar.tsx.
import { useRef, useState, type PointerEvent } from "react";
import {
  flexRender,
  useTable,
  type ColumnFiltersState,
  type ColumnOrderState,
  type ColumnSizingState,
  type ColumnVisibilityState,
  type RowData,
  type SortingState,
} from "@tanstack/react-table";
import { features, moveToTarget, resizeWithNeighbour } from "@/components/data-table/features.js";
import type { DataTableColumn, TableFilter } from "@/components/data-table/features.js";
import { TableToolbar } from "@/components/data-table/TableToolbar.js";
import { cn } from "@minecraft-servers/ui/cn";

interface DataTableProps<TData extends RowData> {
  data: TData[];
  columns: DataTableColumn<TData>[];
  filters?: TableFilter[];
  initialSorting?: SortingState;
  searchPlaceholder?: string;
  emptyMessage?: string;
  /** Filtering is owned by the parent; retain only table-specific controls. */
  externalFiltering?: boolean;
  /** Called when a row's whitespace is clicked (inner buttons/links excluded). */
  onRowClick?: (row: TData) => void;
  /** Stable DOM id used for deep links to a specific row. */
  getRowAnchor?: (row: TData) => string | undefined;
  /** Visually distinguishes a row selected by the parent. */
  isRowHighlighted?: (row: TData) => boolean;
}

export function DataTable<TData extends RowData>({
  data,
  columns,
  filters = [],
  initialSorting = [],
  searchPlaceholder = "Search…",
  emptyMessage = "No rows.",
  externalFiltering = false,
  onRowClick,
  getRowAnchor,
  isRowHighlighted,
}: DataTableProps<TData>) {
  const [sorting, setSorting] = useState<SortingState>(initialSorting);
  const [globalFilter, setGlobalFilter] = useState("");
  const [columnFilters, setColumnFilters] = useState<ColumnFiltersState>([]);
  const [columnOrder, setColumnOrder] = useState<ColumnOrderState>([]);
  const [columnVisibility, setColumnVisibility] = useState<ColumnVisibilityState>({});
  const [columnSizing, setColumnSizing] = useState<ColumnSizingState>({});
  const [resizingId, setResizingId] = useState<string | null>(null);
  const headerRow = useRef<HTMLTableRowElement>(null);
  const [draggingId, setDraggingId] = useState<string | null>(null);
  const [overId, setOverId] = useState<string | null>(null);

  const table = useTable({
    features,
    data,
    columns,
    state: {
      sorting,
      globalFilter,
      columnFilters,
      columnOrder,
      columnVisibility,
      columnSizing,
    },
    onSortingChange: setSorting,
    onGlobalFilterChange: setGlobalFilter,
    onColumnFiltersChange: setColumnFilters,
    onColumnOrderChange: setColumnOrder,
    onColumnVisibilityChange: setColumnVisibility,
    onColumnSizingChange: setColumnSizing,
    globalFilterFn: "includesString",
  });

  // Splice-based reorder, as recommended by the TanStack column-ordering guide.
  const dropOn = (targetId: string) => {
    if (!draggingId || draggingId === targetId) return;
    setColumnOrder(
      moveToTarget(
        table.getVisibleLeafColumns().map((c) => c.id),
        draggingId,
        targetId,
      ),
    );
  };

  const visibleColumns = table.getVisibleLeafColumns();
  const totalSize = visibleColumns.reduce((sum, c) => sum + c.getSize(), 0) || 1;

  // Widths render as percentages of the summed sizes, so the table always fits
  // its container. A drag snapshots the rendered px widths, then moves space
  // between the column and its right neighbour, keeping the total constant.
  const startResize = (event: PointerEvent<HTMLSpanElement>, index: number) => {
    event.preventDefault();
    event.stopPropagation();
    const cells = Array.from(headerRow.current?.children ?? []);
    const start = cells.map((cell) => cell.getBoundingClientRect().width);
    const ids = visibleColumns.map((c) => c.id);
    const startX = event.clientX;
    setResizingId(ids[index]);
    const onMove = (move: globalThis.PointerEvent) => {
      const widths = resizeWithNeighbour(start, index, move.clientX - startX);
      setColumnSizing(Object.fromEntries(ids.map((id, i) => [id, widths[i]])));
    };
    const onUp = () => {
      setResizingId(null);
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", onUp);
    };
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", onUp);
  };

  const rows = table.getRowModel().rows;
  const total = data.length;
  const filtered = table.getFilteredRowModel().rows.length;

  return (
    <div className="flex min-w-0 flex-col gap-2">
      <TableToolbar
        table={table}
        filters={filters}
        searchPlaceholder={searchPlaceholder}
        externalFiltering={externalFiltering}
        globalFilter={globalFilter}
        onGlobalFilterChange={setGlobalFilter}
        onColumnOrderChange={setColumnOrder}
        total={total}
        filtered={filtered}
      />

      <div className="relative overflow-hidden rounded-xl border border-edge bg-panel">
        <table
          className={cn(
            "w-full table-fixed border-collapse text-sm [&>tbody>tr:hover]:bg-raise [&>tbody>tr:last-child>td]:border-b-0",
            resizingId && "cursor-col-resize select-none",
          )}
        >
          <colgroup>
            {visibleColumns.map((column) => (
              <col key={column.id} style={{ width: `${(column.getSize() / totalSize) * 100}%` }} />
            ))}
          </colgroup>
          <thead className="bg-raise">
            {table.getHeaderGroups().map((hg) => (
              <tr key={hg.id} ref={headerRow}>
                {hg.headers.map((header, index) => {
                  const column = header.column;
                  const sorted = column.getIsSorted();
                  return (
                    <th
                      key={header.id}
                      scope="col"
                      aria-sort={
                        sorted === "asc"
                          ? "ascending"
                          : sorted === "desc"
                            ? "descending"
                            : undefined
                      }
                      draggable={!resizingId}
                      onDragStart={() => setDraggingId(column.id)}
                      onDragEnter={() => setOverId(column.id)}
                      onDragOver={(e) => e.preventDefault()}
                      onDrop={(e) => {
                        e.preventDefault();
                        dropOn(column.id);
                        setDraggingId(null);
                        setOverId(null);
                      }}
                      onDragEnd={() => {
                        setDraggingId(null);
                        setOverId(null);
                      }}
                      className={cn(
                        "relative truncate border-b border-edge px-2.5 py-2 text-left text-xs font-semibold text-dim sm:px-4",
                        draggingId && overId === column.id && draggingId !== column.id
                          ? "bg-raise"
                          : undefined,
                      )}
                    >
                      {column.getCanSort() ? (
                        <button
                          type="button"
                          onClick={column.getToggleSortingHandler()}
                          title="Sort (shift-click to multi-sort)"
                          className={cn(
                            "inline-flex cursor-pointer items-center gap-1.5 border-0 bg-transparent p-0 font-inherit font-semibold text-dim hover:text-ink",
                            sorted && "text-ink",
                          )}
                        >
                          {flexRender(column.columnDef.header, header.getContext())}
                          <svg
                            viewBox="0 0 12 12"
                            aria-hidden="true"
                            className="size-3 flex-none fill-current opacity-75"
                          >
                            {sorted === "asc" ? (
                              <path d="M6 2.5 10 8.5H2z" />
                            ) : sorted === "desc" ? (
                              <path d="M6 9.5 2 3.5h8z" />
                            ) : (
                              <path d="M6 1.5 9 5H3zm0 9L3 7h6z" />
                            )}
                          </svg>
                        </button>
                      ) : (
                        flexRender(column.columnDef.header, header.getContext())
                      )}
                      {index < hg.headers.length - 1 && (
                        <span
                          aria-hidden="true"
                          title="Drag to resize, double-click to reset"
                          onPointerDown={(event) => startResize(event, index)}
                          onDoubleClick={() => setColumnSizing({})}
                          className={cn(
                            "absolute inset-y-0 right-0 w-2 cursor-col-resize touch-none after:absolute after:inset-y-1.5 after:right-0 after:w-px after:bg-edge hover:after:w-0.5 hover:after:bg-ok",
                            resizingId === column.id && "after:w-0.5 after:bg-ok",
                          )}
                        />
                      )}
                    </th>
                  );
                })}
              </tr>
            ))}
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr
                key={row.id}
                id={getRowAnchor?.(row.original)}
                className={cn(
                  onRowClick &&
                    "cursor-pointer focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ok",
                  isRowHighlighted?.(row.original) &&
                    "bg-ok/[0.07] outline-1 -outline-offset-1 outline-ok/35",
                )}
                onClick={(e) => {
                  if (!onRowClick) return;
                  const t = e.target as HTMLElement;
                  if (t.closest("a,button,input,select,label,summary")) return;
                  onRowClick(row.original);
                }}
                tabIndex={onRowClick ? 0 : undefined}
                onKeyDown={(event) => {
                  if (!onRowClick || event.target !== event.currentTarget) return;
                  if (event.key !== "Enter" && event.key !== " ") return;
                  event.preventDefault();
                  onRowClick(row.original);
                }}
              >
                {row.getVisibleCells().map((cell) => (
                  <td
                    key={cell.id}
                    className="overflow-hidden border-b border-edge2 px-2.5 py-2 align-middle text-ellipsis sm:px-4"
                  >
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
            ))}
            {!rows.length && (
              <tr>
                <td
                  colSpan={Math.max(1, table.getVisibleLeafColumns().length)}
                  className="p-8 text-center text-dim"
                >
                  {filtered < total
                    ? "Nothing matches the current search or filters."
                    : emptyMessage}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
