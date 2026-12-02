import { VENCORD_SITE } from "~/constants";
import { makeCachedJsonFetch } from "~/util/fetch";

export interface Faq {
    question: string;
    answer: string;
    tags: string[];
}

export const fetchFaq = makeCachedJsonFetch<Faq[]>(VENCORD_SITE + "/faq.json");
