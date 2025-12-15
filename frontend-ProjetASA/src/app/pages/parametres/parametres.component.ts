import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterModule, Router } from '@angular/router';
import { HttpClient, HttpClientModule } from '@angular/common/http';
import { NavSidebarComponent } from '../../shared/nav-sidebar/nav-sidebar.component';
import { AuthService } from '../../services/auth.service';

@Component({
  selector: 'app-parametres',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterModule, HttpClientModule, NavSidebarComponent],
  templateUrl: './parametres.component.html',
  styleUrls: ['./parametres.component.css']
})
export class ParametresComponent implements OnInit {

  settings = {
    notifications: true,
    darkMode: false,
    privacy: 'public' // 'public' or 'private'
  };

  private apiUrl = 'http://localhost:8080';
  currentUserId = 0;

  constructor(private router: Router, private http: HttpClient, private auth: AuthService) {
    const u = this.auth.getCurrentUser();
    this.currentUserId = u ? u.id : 0;
  }

  ngOnInit(): void {
    // Load persisted dark mode preference
    const dark = localStorage.getItem('darkMode') === 'true';
    this.settings.darkMode = dark;
    this.applyDarkMode();

    // Load user privacy settings from backend
    if (this.currentUserId) {
      this.loadUserSettings();
    }
  }

  loadUserSettings() {
    this.http.get<any>(`${this.apiUrl}/users/${this.currentUserId}`).subscribe(user => {
      this.settings.privacy = user.defaultPrivacy ? 'private' : 'public';
    }, err => console.error('Erreur chargement paramètres', err));
  }

  toggleNotifications() {
    this.settings.notifications = !this.settings.notifications;
  }

  toggleDarkMode() {
    // ngModel already updated the value, just apply it
    localStorage.setItem('darkMode', String(this.settings.darkMode));
    this.applyDarkMode();
  }

  private applyDarkMode() {
    if (this.settings.darkMode) {
      document.body.classList.add('dark-mode');
    } else {
      document.body.classList.remove('dark-mode');
    }
  }

  logout() {
    this.router.navigate(['/login']);
  }

  saveSettings() {
    if (!this.currentUserId) {
      alert('Utilisateur non connecté');
      return;
    }

    // Save privacy settings
    const isPrivate = this.settings.privacy === 'private';
    console.log('Sauvegarde des paramètres:', {
      userId: this.currentUserId,
      privacy: this.settings.privacy,
      isPrivate: isPrivate
    });

    this.http.put(`${this.apiUrl}/users/${this.currentUserId}/privacy`, {
      defaultPrivacy: isPrivate
    }).subscribe(response => {
      console.log('Réponse serveur:', response);
      alert('Paramètres sauvegardés ! Tous vos posts ont été mis à jour. La page va se recharger.');
      // Recharger la page pour mettre à jour tous les posts affichés
      window.location.reload();
    }, err => {
      console.error('Erreur sauvegarde:', err);
      alert('Erreur lors de la sauvegarde: ' + (err.error?.error || err.message));
    });
  }

  confirmDeleteAccount() {
    const confirmation = confirm(
      '⚠️ ATTENTION : Cette action est irréversible !\n\n' +
      'Êtes-vous sûr de vouloir supprimer définitivement votre compte ?\n\n' +
      'Cela supprimera :\n' +
      '• Votre profil\n' +
      '• Tous vos posts\n' +
      '• Tous vos messages\n' +
      '• Toutes vos connexions (amis et demandes)\n\n' +
      'Tapez OK pour confirmer la suppression.'
    );

    if (confirmation) {
      const doubleConfirm = confirm(
        'Dernière confirmation : Voulez-vous vraiment supprimer votre compte ?'
      );
      
      if (doubleConfirm) {
        this.deleteAccount();
      }
    }
  }

  deleteAccount() {
    if (!this.currentUserId) {
      alert('Utilisateur non connecté');
      return;
    }

    console.log('Suppression du compte utilisateur ID:', this.currentUserId);
    
    this.auth.deleteAccount(this.currentUserId).subscribe(
      response => {
        if (response) {
          alert('Votre compte a été supprimé avec succès. Vous allez être redirigé vers la page de connexion.');
          // La redirection est gérée par auth.service
        } else {
          alert('Erreur lors de la suppression du compte');
        }
      },
      err => {
        console.error('Erreur suppression compte:', err);
        alert('Erreur lors de la suppression: ' + (err.error?.error || err.message));
      }
    );
  }
}
