import { apiRequest } from "./http";
import type { Beneficiary } from "@/types/api";

export interface CreateBeneficiaryPayload {
  name: string;
  account_number: string;
  bank_name: string;
}

export function fetchBeneficiaries(): Promise<Beneficiary[]> {
  return apiRequest<Beneficiary[]>("/api/v1/beneficiaries");
}

export function createBeneficiary(payload: CreateBeneficiaryPayload): Promise<Beneficiary> {
  return apiRequest<Beneficiary>("/api/v1/beneficiaries", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export function deleteBeneficiary(id: string): Promise<void> {
  return apiRequest<void>(`/api/v1/beneficiaries/${id}`, {
    method: "DELETE",
  });
}
