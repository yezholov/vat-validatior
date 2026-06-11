import { motion } from "motion/react";
import { Check, History, X } from "lucide-react";
import type { VatResponse } from "../model/types";
import { formatTimestamp } from "../model/format";
import { softSpring } from "./animation";

interface RecentInquiriesProps {
  items: VatResponse[];
  isHistoryLoading: boolean;
  showUnavailable: boolean;
  onSelect: (vatNumber: string) => void;
}

export function RecentInquiries({
  items,
  showUnavailable,
  isHistoryLoading,
  onSelect,
}: RecentInquiriesProps) {
  if (isHistoryLoading) {
    return <></>;
  }

  if (items.length === 0) {
    return null;
  }

  return (
    <motion.div
      key="recent-searches"
      layout
      initial={{ opacity: 0, y: 16, filter: "blur(8px)" }}
      animate={{ opacity: 1, y: 0, filter: "blur(0px)" }}
      exit={{ opacity: 0, y: 8, filter: "blur(6px)", scale: 0.98 }}
      transition={{ ...softSpring, delay: 0.1 }}
      className={`relative overflow-hidden rounded-3xl border border-neutral-200/70 bg-white/75 p-6 shadow-[0_8px_40px_-8px_rgba(0,0,0,0.12),0_2px_8px_-2px_rgba(0,0,0,0.06)] backdrop-blur-2xl dark:border-neutral-700/70 dark:bg-neutral-900/75 dark:shadow-[0_8px_40px_-8px_rgba(0,0,0,0.45),0_2px_8px_-2px_rgba(0,0,0,0.35)] ${showUnavailable ? "scale-[0.98]" : ""}`}
    >
      <div
        className={`transition-all duration-300 ${showUnavailable ? "blur-md pointer-events-none" : ""}`}
      >
        <div className="mb-4 flex items-center gap-2 px-1 text-sm font-medium tracking-wide text-neutral-500 dark:text-neutral-400">
          <History className="h-4 w-4" />
          Recent Inquiries
        </div>
        <div className="space-y-2">
          {items.map((item) => (
            <motion.button
              key={`${item.vatNumber}-${item.requestDate}`}
              whileHover={{
                scale: 1.01,
                backgroundColor: window.matchMedia('(prefers-color-scheme: dark)').matches
                  ? "rgba(38, 38, 38, 0.9)" // tailwind neutral-800 approx in dark with some opacity
                  : "rgba(255, 255, 255, 0.75)",
              }}
              whileTap={{ scale: 0.98 }}
              onClick={() => onSelect(item.vatNumber)}
              className="flex w-full cursor-pointer items-center justify-between rounded-2xl border border-neutral-200/30 bg-white/40 p-3.5 text-left transition-all hover:shadow-[0_2px_12px_rgba(0,0,0,0.04)] dark:border-neutral-700/40 dark:bg-neutral-800/50 hover:bg-white/50 hover:dark:bg-neutral-800/40"
            >
              <div>
                <div className="font-mono text-sm text-neutral-800 dark:text-neutral-100">
                  {item.vatNumber}
                </div>
                <div className="mt-0.5 text-xs text-neutral-500 dark:text-neutral-400">
                  {item.name || ""}
                </div>
              </div>
              <div className="flex flex-col items-end gap-1">
                <div
                  className={`flex items-center gap-1 rounded-full border px-2 py-0.5 text-[10px] ${
                    item.valid
                      ? "border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-950/40 dark:bg-emerald-950/40 dark:text-emerald-400"
                      : "border-red-200 bg-red-50 text-red-700 dark:border-red-950/40 dark:bg-red-950/40 dark:text-red-400"
                  }`}
                >
                  {item.valid ? (
                    <Check className="h-2.5 w-2.5" />
                  ) : (
                    <X className="h-2.5 w-2.5" />
                  )}
                  {item.valid ? "Valid" : "Invalid"}
                </div>
                <div className="text-[10px] text-neutral-400 dark:text-neutral-500">
                  {formatTimestamp(item.requestDate)}
                </div>
              </div>
            </motion.button>
          ))}
        </div>
      </div>
    </motion.div>
  );
}
