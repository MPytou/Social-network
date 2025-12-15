import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface MessageDto {
  id?: number;
  sendID: number;
  receiveID: number;
  content: string;
}

@Injectable({ providedIn: 'root' })
export class MessagesService {
  private apiUrl = 'http://localhost:8080/messages';
  private convUrl = 'http://localhost:8080/conversations';

  constructor(private http: HttpClient) {}

  getConversation(senderId: number, receiveId: number): Observable<MessageDto[]> {
    return this.http.get<MessageDto[]>(`${this.apiUrl}?senderId=${senderId}&receiveId=${receiveId}`);
  }

  sendMessage(msg: MessageDto): Observable<MessageDto> {
    return this.http.post<MessageDto>(this.apiUrl, msg);
  }

  getConversations(userId: number): Observable<{ peerId: number; peerName: string; lastText: string }[]> {
    return this.http.get<{ peerId: number; peerName: string; lastText: string }[]>(`${this.convUrl}?userId=${userId}`);
  }
}
