import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface FriendUser { id: number; username: string; email: string; role: string; }

@Injectable({ providedIn: 'root' })
export class FriendsService {
  private apiUrl = 'http://localhost:8080/friends';
  private usersUrl = 'http://localhost:8080/auth/users';

  constructor(private http: HttpClient) {}

  getFriends(userId: number): Observable<FriendUser[]> {
    return this.http.get<FriendUser[]>(`${this.apiUrl}?userId=${userId}`);
  }

  addFriend(userId: number, friendId: number): Observable<any> {
    return this.http.post(this.apiUrl, { userId, friendId });
  }

  removeFriend(userId: number, friendId: number): Observable<any> {
    return this.http.delete(`${this.apiUrl}/${userId}/${friendId}`);
  }

  getAllUsers(): Observable<FriendUser[]> {
    return this.http.get<FriendUser[]>(this.usersUrl);
  }
}
