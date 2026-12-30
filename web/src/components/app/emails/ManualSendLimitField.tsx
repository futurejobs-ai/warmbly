import React, { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import toast from "react-hot-toast/headless";
import { getSendLimit, updateSendLimit } from "@/lib/api/client/app/emails/sendLimit";

// Saves on its own button: the limit lives outside the mailbox's save bar.
export default function ManualSendLimitField({ mailboxId }: { mailboxId: string }) {
    const queryClient = useQueryClient();
    const key = ["emails", mailboxId, "send-limit"];
    const { data, isError } = useQuery({ queryKey: key, queryFn: () => getSendLimit(mailboxId) });
    const [draft, setDraft] = useState<string | null>(null);
    const save = useMutation({
        mutationFn: (limit: number | null) => updateSendLimit(mailboxId, limit),
        onSuccess: (next) => {
            queryClient.setQueryData(key, next);
            setDraft(null);
            toast.success("Daily send limit saved");
        },
        onError: (error) => toast.error(error instanceof Error ? error.message : "Could not save the limit"),
    });

    if (isError) return <p className="text-[11px] text-slate-400">Daily send limit could not be loaded.</p>;

    const value = draft ?? String(data?.daily_limit ?? "");
    const parsed = value === "" ? null : Number(value);
    const valid = parsed === null || (Number.isInteger(parsed) && parsed >= 1 && parsed <= (data?.max ?? 0));

    return (
        <div>
            <label htmlFor="manual-send-limit" className="block text-[12px] font-medium text-slate-700 mb-1">
                Daily send limit (single and API emails)
            </label>
            <div className="flex gap-2">
                <input
                    id="manual-send-limit"
                    type="number"
                    min={1}
                    max={data?.max}
                    value={value}
                    onChange={(e) => setDraft(e.target.value)}
                    placeholder="Default"
                    disabled={!data}
                    className="h-9 w-full rounded-md border border-slate-200 px-3 text-right text-[13px]"
                />
                <button
                    type="button"
                    onClick={() => save.mutate(parsed)}
                    disabled={draft === null || !valid || save.isPending}
                    className="h-9 rounded-md bg-slate-900 px-3 text-[12px] font-medium text-white disabled:opacity-40"
                >
                    Save
                </button>
            </div>
            {data && (
                <p className="text-[10.5px] text-slate-400 mt-1 leading-relaxed">
                    Applies today: {data.today} emails, of which {data.today_new_conversations} can be new conversations. Leave empty for the
                    default. Maximum {data.max} for this mailbox. New or unhealthy mailboxes get less than the number entered.
                </p>
            )}
        </div>
    );
}
