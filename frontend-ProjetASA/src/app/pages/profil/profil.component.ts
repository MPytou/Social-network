import { Component, OnInit, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterModule, Router, ActivatedRoute } from '@angular/router';
import { HttpClient, HttpClientModule } from '@angular/common/http';
import { NavSidebarComponent } from '../../shared/nav-sidebar/nav-sidebar.component';
import { FriendsService, FriendUser } from '../../services/friends.service';
import { AuthService } from '../../services/auth.service';
import { FriendRequestsService, FriendRequest } from '../../services/friend-requests.service';
import { forkJoin, Subscription } from 'rxjs';
import { take } from 'rxjs/operators';

@Component({
  selector: 'app-profil',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterModule, HttpClientModule, NavSidebarComponent],
  templateUrl: './profil.component.html',
  styleUrls: ['./profil.component.css']
})
export class ProfilComponent implements OnInit, OnDestroy {

  // Exemple de données utilisateur
  user = {
    username: 'Utilisateur',
    bio: 'Bonjour, je suis sur ce réseau social !'
  };

  editMode = false;

  friends: FriendUser[] = [];
  allUsers: FriendUser[] = [];
  currentUserId = 0;
  viewedUsername = '';
  viewedUserId = 0;
  isViewingOther = false;
  isAlreadyFriend = false;
  viewedUserIsPrivate = false;
  requestAlreadySent = false;
  pendingRequests: FriendRequest[] = [];
  sentRequests: { [userId: number]: boolean } = {};
  isSendingRequest: { [userId: number]: boolean } = {};
  selectedUserId: number | null = null;
  private apiUrl = 'http://localhost:8080';
  private subscriptions: Subscription[] = [];

  constructor(private router: Router, private route: ActivatedRoute, private http: HttpClient, private friendsService: FriendsService, private friendRequestsService: FriendRequestsService, public auth: AuthService) {
    const current = this.auth.getCurrentUser();
    if (current) {
      this.currentUserId = current.id || 0;
    }
  }

  private dataLoaded = false;

  ngOnInit() {
    console.log('ProfilComponent ngOnInit appelé');
    console.log('currentUserId au ngOnInit:', this.currentUserId);
    const targetUser = this.route.snapshot.queryParams['user'];
    if (targetUser && targetUser !== this.auth.getCurrentUser()?.username) {
      this.isViewingOther = true;
      this.viewedUsername = targetUser;
      this.user.username = targetUser;
      this.loadViewedUserData();
      this.loadSentRequests();
    } else {
      this.isViewingOther = false;
      const current = this.auth.getCurrentUser();
      console.log('Utilisateur actuel:', current);
      if (current) {
        this.user.username = current.username;
        this.currentUserId = current.id || 0;
        console.log('currentUserId mis à jour:', this.currentUserId);
      }
      if (this.currentUserId && !this.dataLoaded) {
        this.dataLoaded = true;
        this.refreshFriends();
        this.loadPendingRequests();
        this.loadSentRequests();
      } else {
        console.warn('currentUserId est 0 ou invalide, impossible de charger les amis');
      }
    }
  }

  loadViewedUserData() {
    this.friendsService.getAllUsers().subscribe(users => {
      const target = users.find(u => u.username === this.viewedUsername);
      if (target) {
        this.viewedUserId = target.id;
        this.checkIfFriend();
        this.loadViewedUserPrivacy();
        this.updateRequestAlreadySent();
      }
    });
  }

  loadViewedUserPrivacy() {
    if (!this.viewedUserId) return;
    this.http.get<any>(`${this.apiUrl}/users/${this.viewedUserId}`).subscribe(user => {
      this.viewedUserIsPrivate = user.defaultPrivacy || false;
    });
  }

  loadPendingRequests() {
    if (!this.currentUserId) return;
    console.log('loadPendingRequests appelé pour userId:', this.currentUserId);
    const sub = this.friendRequestsService.getPendingRequests(this.currentUserId).pipe(take(1)).subscribe(requests => {
      this.pendingRequests = requests;
      console.log('Demandes en attente:', requests);
    });
    this.subscriptions.push(sub);
  }

  loadSentRequests() {
    if (!this.currentUserId) return;
    const sub = this.friendRequestsService.getSentRequests(this.currentUserId).pipe(take(1)).subscribe(requests => {
      const map: { [id: number]: boolean } = {};
      requests.forEach(r => {
        map[r.toUserId] = true;
      });
      this.sentRequests = map;
      this.updateRequestAlreadySent();
    });
    this.subscriptions.push(sub);
  }

  private updateRequestAlreadySent() {
    if (this.isViewingOther && this.viewedUserId) {
      this.requestAlreadySent = !!this.sentRequests[this.viewedUserId];
    }
  }

  checkIfFriend() {
    if (!this.currentUserId || !this.viewedUserId) return;
    this.friendsService.getFriends(this.currentUserId).subscribe(list => {
      this.isAlreadyFriend = list.some(f => f.id === this.viewedUserId);
    });
  }

  refreshFriends() {
    if (!this.currentUserId) return;
    
    console.log('refreshFriends appelé pour userId:', this.currentUserId);
    
    // Charger les amis et tous les utilisateurs en parallèle, avec take(1) pour s'assurer qu'on ne s'abonne qu'une fois
    const sub = forkJoin({
      friends: this.friendsService.getFriends(this.currentUserId).pipe(take(1)),
      allUsers: this.friendsService.getAllUsers().pipe(take(1))
    }).subscribe({
      next: (result) => {
        // Gérer null de manière défensive
        this.friends = result.friends || [];
        const friendIds = this.friends.map(f => f.id);
        this.allUsers = (result.allUsers || [])
          .filter(u => u.id !== this.currentUserId && !friendIds.includes(u.id))
          .sort((a, b) => a.username.localeCompare(b.username));
        console.log('Amis chargés:', this.friends);
        console.log('Utilisateurs disponibles:', this.allUsers);
      },
      error: (err) => {
        console.error('Erreur chargement données:', err);
        this.friends = [];
        this.allUsers = [];
      }
    });
    this.subscriptions.push(sub);
  }

  updateAvailableUsers() {
    // Cette fonction n'est plus nécessaire mais on la garde pour compatibilité
    this.refreshFriends();
  }

  isFriend(userId: number): boolean {
    return !!this.friends?.some(f => f.id === userId);
  }

  hasSentRequest(userId: number): boolean {
    return !!this.sentRequests[userId];
  }

  get filteredUsers(): FriendUser[] {
    return this.allUsers;
  }

  sendFriendRequest(toUserId?: number) {
    if (!this.currentUserId) return;
    const targetId = toUserId || this.viewedUserId;
    if (!targetId) return;
    this.isSendingRequest[targetId] = true;
    this.friendRequestsService.sendFriendRequest(this.currentUserId, targetId).subscribe({
      next: () => {
        alert('Demande d\'ami envoyée !');
        this.requestAlreadySent = true;
        this.sentRequests[targetId] = true;
      },
      error: err => {
        const message = err.error?.error || 'Erreur lors de l\'envoi';
        alert(message);
        // Si la demande existe déjà, on marque quand même comme envoyée pour mettre à jour l'UI
        if (message.includes('Demande déjà envoyée')) {
          this.requestAlreadySent = true;
          this.sentRequests[targetId] = true;
        }
      },
      complete: () => {
        this.isSendingRequest[targetId] = false;
        if (this.selectedUserId === targetId) {
          this.selectedUserId = null;
        }
      }
    });
  }

  acceptRequest(requestId: number) {
    this.friendRequestsService.acceptRequest(requestId).subscribe(() => {
      alert('Demande acceptée !');
      this.loadPendingRequests();
      this.dataLoaded = false; // Reset pour permettre le rechargement
      this.refreshFriends();
    });
  }

  rejectRequest(requestId: number) {
    this.friendRequestsService.rejectRequest(requestId).subscribe(() => {
      alert('Demande refusée');
      this.loadPendingRequests();
    });
  }

  removeFriend(friendId: number) {
    if (!this.currentUserId) return;
    this.friendsService.removeFriend(this.currentUserId, friendId).subscribe(() => this.refreshFriends());
  }

  toggleEdit() {
    this.editMode = !this.editMode;
  }

  saveProfile() {
    // Ici tu peux ajouter une sauvegarde via API si besoin
    this.editMode = false;
  }

  logout() {
    this.router.navigate(['/login']);
  }

  ngOnDestroy() {
    console.log('ProfilComponent détruit, nettoyage des subscriptions');
    this.subscriptions.forEach(sub => sub.unsubscribe());
  }
}
