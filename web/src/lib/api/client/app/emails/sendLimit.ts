import Request from "../../Request";

export interface SendLimit {
    daily_limit: number | null;
    max: number;
    today: number;
    today_new_conversations: number;
}

export function getSendLimit(id: string): Promise<SendLimit> {
    return Request<SendLimit>({ method: "GET", url: `/emails/${id}/send-limit`, authorization: true });
}

export function updateSendLimit(id: string, daily_limit: number | null): Promise<SendLimit> {
    return Request<SendLimit>({ method: "PUT", url: `/emails/${id}/send-limit`, data: { daily_limit }, authorization: true });
}
