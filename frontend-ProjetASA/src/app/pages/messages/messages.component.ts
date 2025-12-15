import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterModule, Router } from '@angular/router';
import { HttpClientModule } from '@angular/common/http';
import { MessagesService, MessageDto } from '../../services/messages.service';
import { FriendsService, FriendUser } from '../../services/friends.service';
import { AuthService } from '../../services/auth.service';
import { NavSidebarComponent } from '../../shared/nav-sidebar/nav-sidebar.component';

interface Message {
  sender: string;
  content: string;
}

interface Conversation {
  id: number;
  name: string; // nom du contact
  messages: Message[];
}

@Component({
  selector: 'app-messages',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterModule, HttpClientModule, NavSidebarComponent],
  templateUrl: './messages.component.html',
  styleUrls: ['./messages.component.css']
})
export class MessagesComponent {

  conversations: Conversation[] = [];
  friends: FriendUser[] = [];
  selectedFriendId: number | null = null;

  selectedConversation: Conversation | null = null;
  newMessageContent: string = '';
  searchTerm = '';
  currentUserId = 0;

  constructor(private router: Router, private messagesService: MessagesService, private friendsService: FriendsService, private auth: AuthService) {}

  ngOnInit() {
    const u = this.auth.getCurrentUser();
    this.currentUserId = u ? u.id : 0;
    if (!this.currentUserId) return;

    this.loadConversations();
    this.loadFriends();
  }

  loadConversations() {
    this.messagesService.getConversations(this.currentUserId).subscribe(list => {
      this.conversations = list.map(item => ({
        id: item.peerId,
        name: item.peerName,
        messages: item.lastText ? [{ sender: item.peerName, content: item.lastText }] : []
      }));
    });
  }

  loadFriends() {
    this.friendsService.getFriends(this.currentUserId).subscribe(f => {
      this.friends = (f || []).sort((a, b) => a.username.localeCompare(b.username));
    });
  }

  get filteredConversations(): Conversation[] {
    const term = this.searchTerm.toLowerCase().trim();
    if (!term) return this.conversations;
    return this.conversations.filter(c => c.name.toLowerCase().includes(term));
  }

  get filteredFriends(): FriendUser[] {
    const term = this.searchTerm.toLowerCase().trim();
    return this.friends
      .filter(f => f.username.toLowerCase().includes(term))
      .sort((a, b) => a.username.localeCompare(b.username));
  }

  selectConversation(convo: Conversation) {
    this.selectedConversation = convo;
    // load messages from backend for current user and selected peer
    const peerId = convo.id; // using convo.id as peer user id
    this.messagesService.getConversation(this.currentUserId, peerId).subscribe((msgs) => {
      // Map backend DTOs to UI messages
      this.selectedConversation!.messages = msgs.map(m => ({
        sender: m.sendID === this.currentUserId ? 'Vous' : convo.name,
        content: m.content
      }));
    });
  }

  sendMessage() {
    if (!this.selectedConversation || this.newMessageContent.trim() === '') return;
    const peerId = this.selectedConversation.id;
    // prevent sending message to self
    if (peerId === this.currentUserId) {
      alert('Vous ne pouvez pas vous envoyer un message à vous-même');
      return;
    }
    const payload: MessageDto = {
      sendID: this.currentUserId,
      receiveID: peerId,
      content: this.newMessageContent
    };
    this.messagesService.sendMessage(payload).subscribe(created => {
      this.selectedConversation!.messages.push({ sender: 'Vous', content: created.content });
      this.newMessageContent = '';
    });
  }

  startConversation(friend: FriendUser) {
    // if a conversation already exists, open it; otherwise create a new empty one
    let convo = this.conversations.find(c => c.id === friend.id);
    if (!convo) {
      convo = { id: friend.id, name: friend.username, messages: [] };
      this.conversations.push(convo);
    }
    this.selectConversation(convo);
  }

  startConversationById() {
    if (!this.selectedFriendId) return;
    const friend = this.friends.find(f => f.id === this.selectedFriendId);
    if (!friend) return;
    this.startConversation(friend);
  }

  preview(convo: Conversation): string {
    if (!convo.messages || convo.messages.length === 0) return 'Aucun message';
    return convo.messages[convo.messages.length - 1].content || 'Aucun message';
  }

  backToList() {
    this.selectedConversation = null;
  }

  logout() {
    this.router.navigate(['/login']);
  }
}
