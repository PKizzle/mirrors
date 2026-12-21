/*
Copyright 2021.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha2

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	admission "sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// log is for logging in this package.
var secretmirrorlog = logf.Log.WithName("secretmirror-resource")

func (r *SecretMirror) SetupWebhookWithManager(mgr ctrl.Manager) error {
	// controller-runtime v0.15+ requires WithDefaulter/WithValidator to register
	// the mutating/validating webhooks; without them .Complete() registers nothing
	// and the /mutate|validate-...-v1alpha2-secretmirror paths return 404.
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		WithDefaulter(r).
		WithValidator(r).
		Complete()
}

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/mutate-mirrors-kts-studio-v1alpha2-secretmirror,mutating=true,failurePolicy=fail,sideEffects=None,groups=mirrors.kts.studio,resources=secretmirrors,verbs=create;update,versions=v1alpha2,name=msecretmirror.kb.io,admissionReviewVersions={v1,v1beta1}
var _ admission.CustomDefaulter = &SecretMirror{}

// Default implements admission.CustomDefaulter so a webhook will be registered for the type
func (r *SecretMirror) Default(ctx context.Context, obj runtime.Object) error {
	sm := obj.(*SecretMirror)
	if sm.Spec.PollPeriodSeconds == 0 {
		sm.Spec.PollPeriodSeconds = 3 * 60 // 3 minutes
	}

	if sm.Spec.Source.Type == "" {
		sm.Spec.Source.Type = SourceTypeSecret
	}

	if sm.Spec.Source.Type == SourceTypeVault {
		sm.Spec.Source.Vault.Default(sm.Namespace)
	}

	if sm.Spec.Source.Name == "" {
		sm.Spec.Source.Name = sm.Name
	}

	if sm.Spec.Destination.Type == "" {
		sm.Spec.Destination.Type = DestTypeNamespaces
	}

	if sm.Spec.DeletePolicy == "" {
		sm.Spec.DeletePolicy = DeletePolicyDelete
	}

	if sm.Spec.Destination.Type == DestTypeVault {
		sm.Spec.Destination.Vault.Default(sm.Namespace)
		sm.Spec.DeletePolicy = DeletePolicyRetain
	}
	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
//+kubebuilder:webhook:path=/validate-mirrors-kts-studio-v1alpha2-secretmirror,mutating=false,failurePolicy=fail,sideEffects=None,groups=mirrors.kts.studio,resources=secretmirrors,verbs=create;update,versions=v1alpha2,name=vsecretmirror.kb.io,admissionReviewVersions={v1,v1beta1}

var _ admission.CustomValidator = &SecretMirror{}

// ValidateCreate implements admission.CustomValidator so a webhook will be registered for the type
func (r *SecretMirror) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	sm := obj.(*SecretMirror)
	var warnings admission.Warnings
	secretmirrorlog.Info("validate create", "name", sm.Name)

	if sm.Spec.Destination.Type == "" {
		return warnings, errors.New("destination type must be one of the following: `namespaces`, `vault")
	}

	if sm.Spec.Source.Name == "" {
		return warnings, errors.New("source name is required")
	}

	if sm.Spec.Destination.Type == DestTypeNamespaces {
		if len(sm.Spec.Destination.Namespaces) == 0 {
			return warnings, errors.New("destination namespaces are empty")
		} else {
			for i, nsRegex := range sm.Spec.Destination.Namespaces {
				if nsRegex == "" {
					return warnings, fmt.Errorf("destination namespace #%d is empty", i)
				}
				_, err := regexp.Compile(nsRegex)
				if err != nil {
					return warnings, fmt.Errorf("destination namespace #%d has a problem compiling: %s", i, err)
				}
			}
		}
	}

	if sm.Spec.Destination.Type == DestTypeVault {
		if err := sm.Spec.Destination.Vault.Validate(); err != nil {
			return warnings, err
		}
	}

	if sm.Spec.DeletePolicy != "" && sm.Spec.DeletePolicy != DeletePolicyDelete && sm.Spec.DeletePolicy != DeletePolicyRetain {
		return warnings, errors.New("deletePolicy must be one of the following: `delete`, `retain`")
	}

	return warnings, nil
}

// ValidateUpdate implements admission.CustomValidator so a webhook will be registered for the type
func (r *SecretMirror) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	sm := newObj.(*SecretMirror)
	secretmirrorlog.Info("validate update", "name", sm.Name)
	return r.ValidateCreate(ctx, newObj)
}

// ValidateDelete implements admission.CustomValidator so a webhook will be registered for the type
func (r *SecretMirror) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	sm := obj.(*SecretMirror)
	secretmirrorlog.Info("validate delete", "name", sm.Name)
	// TODO(user): fill in your validation logic upon object deletion.
	return nil, nil
}
