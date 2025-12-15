import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterModule, Router } from '@angular/router';
import { AuthService } from '../../services/auth.service';

@Component({
  selector: 'app-register',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterModule],
  templateUrl: './register.component.html',
  styleUrls: ['./register.component.css']
})
export class RegisterComponent {
  username = '';
  password = '';
  passwordConfirm = '';
  email = '';
  errorMessage = '';
  successMessage = '';
  loading = false;

  constructor(private router: Router, private auth: AuthService) {}

  onRegister() {
    this.errorMessage = '';
    this.successMessage = '';

    if (!this.username.trim() || !this.password.trim()) {
      this.errorMessage = 'Username et password sont requis.';
      return;
    }

    if (this.password !== this.passwordConfirm) {
      this.errorMessage = 'Les mots de passe ne correspondent pas.';
      return;
    }

    if (this.password.length < 4) {
      this.errorMessage = 'Le mot de passe doit faire au moins 4 caractères.';
      return;
    }

    this.loading = true;

    this.auth.register(this.username.trim(), this.password, this.email.trim()).subscribe(
      (response: any) => {
        this.loading = false;
        if (response) {
          this.successMessage = 'Compte créé avec succès ! Redirection...';
          setTimeout(() => this.router.navigate(['/home']), 1500);
        } else {
          this.errorMessage = 'Erreur lors de la création du compte (username déjà utilisé ?)';
        }
      },
      (error: any) => {
        this.loading = false;
        this.errorMessage = 'Erreur serveur lors de la création du compte.';
        console.error(error);
      }
    );
  }

  goToLogin() {
    this.router.navigate(['/login']);
  }
}
