import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface FriendRequest {
  id: number;
  fromUserId: number;
  fromName: string;
  toUserId: number;
  toName?: string;
  status: string;
}

@Injectable({ providedIn: 'root' })
export class FriendRequestsService {
  private apiUrl = 'http://localhost:8080';

  constructor(private http: HttpClient) {}

  sendFriendRequest(fromUserId: number, toUserId: number): Observable<any> {
    return this.http.post(`${this.apiUrl}/friend-requests`, { fromUserId, toUserId });
  }

  getPendingRequests(userId: number): Observable<FriendRequest[]> {
    return this.http.get<FriendRequest[]>(`${this.apiUrl}/friend-requests?userId=${userId}`);
  }

  getSentRequests(userId: number): Observable<FriendRequest[]> {
    return this.http.get<FriendRequest[]>(`${this.apiUrl}/friend-requests?fromUserId=${userId}`);
  }

  acceptRequest(requestId: number): Observable<any> {
    return this.http.put(`${this.apiUrl}/friend-requests/${requestId}/accept`, {});
  }

  rejectRequest(requestId: number): Observable<any> {
    return this.http.put(`${this.apiUrl}/friend-requests/${requestId}/reject`, {});
  }
}
